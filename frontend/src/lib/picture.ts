/**
 * Gives someone a picture file: with the share sheet on a phone, else as a download.
 *
 * A phone that can do neither gets the address of the picture back, to show it for holding
 * down. Whoever shows it lets go of it with URL.revokeObjectURL. iPhones open the share
 * sheet only straight after a tap, so nothing may be waited for before this.
 */
export async function givePicture(file: File): Promise<string> {
  if (matchMedia('(pointer: coarse)').matches) {
    if (navigator.canShare?.({ files: [file] })) {
      try {
        await navigator.share({ files: [file] })
        return ''
      } catch (err) {
        if ((err as Error).name === 'AbortError') return '' // closed by the person
      }
    }
    return URL.createObjectURL(file)
  }
  const url = URL.createObjectURL(file)
  const link = document.createElement('a')
  link.href = url
  link.download = file.name
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 10_000)
  return ''
}
