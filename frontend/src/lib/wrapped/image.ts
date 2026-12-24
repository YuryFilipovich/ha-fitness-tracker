import cyrillic from '@fontsource-variable/onest/files/onest-cyrillic-wght-normal.woff2?url'
import latinExt from '@fontsource-variable/onest/files/onest-latin-ext-wght-normal.woff2?url'
import latin from '@fontsource-variable/onest/files/onest-latin-wght-normal.woff2?url'

// An SVG that is drawn as an image cannot see the page's fonts, so they travel
// inside it. One family per file lets the browser pick by character.
const files = { OnestLatin: latin, OnestLatinExt: latinExt, OnestCyrillic: cyrillic }
let fonts: Promise<string> | undefined

async function loadFonts(): Promise<string> {
  const faces = await Promise.all(
    Object.entries(files).map(async ([family, url]) => {
      const res = await fetch(url)
      if (!res.ok) throw new Error(`font ${res.status}`)
      return `@font-face{font-family:${family};font-weight:100 900;src:url(${await dataUrl(await res.blob())})}`
    }),
  )
  return faces.join('')
}

function dataUrl(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(reader.result as string)
    reader.onerror = () => reject(reader.error)
    reader.readAsDataURL(blob)
  })
}

/** Draws a card as a PNG, at its full size or `scale` times that. */
export async function toPng(svg: SVGSVGElement, scale = 1): Promise<Blob> {
  fonts ??= loadFonts()
  let css: string
  try {
    css = await fonts
  } catch (err) {
    fonts = undefined // try again next time
    throw err
  }
  const [width, height] = [svg.viewBox.baseVal.width * scale, svg.viewBox.baseVal.height * scale]
  const copy = svg.cloneNode(true) as SVGSVGElement
  copy.setAttribute('width', String(width))
  copy.setAttribute('height', String(height))
  copy.setAttribute('font-family', Object.keys(files).join(', ') + ', sans-serif')
  const style = document.createElementNS('http://www.w3.org/2000/svg', 'style')
  style.textContent = css
  copy.prepend(style)

  const image = new Image()
  image.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(new XMLSerializer().serializeToString(copy))
  await image.decode()
  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const context = canvas.getContext('2d')!
  context.drawImage(image, 0, 0)
  // Safari can finish an embedded font only after the first drawing.
  await new Promise((resolve) => setTimeout(resolve, 150))
  context.drawImage(image, 0, 0)
  return new Promise((resolve, reject) =>
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error('no image'))), 'image/png'),
  )
}
