/** A file as the readers see it: one that was chosen, or one inside a zip file. */
export type Entry = { name: string; size: number; stream: () => ReadableStream<Uint8Array<ArrayBuffer>> }

/** A problem that the person can do something about. The message is shown as it is. */
export class ImportError extends Error {}

const bytes = async (blob: Blob, from: number, to: number) => new DataView(await blob.slice(from, to).arrayBuffer())

/**
 * Lists the files in a zip file without unpacking it. Only the end of the file is read
 * here; each entry is unpacked piece by piece when it is streamed, so an export that is
 * far larger than the memory of a phone can be read.
 */
async function unzip(file: Blob): Promise<Entry[]> {
  const broken = new ImportError('This zip file is incomplete. Export it again.')
  const tailStart = Math.max(0, file.size - 65_557)
  const tail = await bytes(file, tailStart, file.size)
  let end = tail.byteLength - 22
  while (end >= 0 && tail.getUint32(end, true) !== 0x06054b50) end--
  if (end < 0) throw broken
  let count = tail.getUint16(end + 10, true)
  let size = tail.getUint32(end + 12, true)
  let start = tail.getUint32(end + 16, true)
  if (count === 0xffff || size === 0xffffffff || start === 0xffffffff) {
    // More than 4 GB: the real numbers are in a second, larger record.
    const locator = await bytes(file, tailStart + end - 20, tailStart + end)
    if (locator.byteLength < 20 || locator.getUint32(0, true) !== 0x07064b50) throw broken
    const at = Number(locator.getBigUint64(8, true))
    const record = await bytes(file, at, at + 56)
    if (record.byteLength < 56 || record.getUint32(0, true) !== 0x06064b50) throw broken
    count = Number(record.getBigUint64(32, true))
    size = Number(record.getBigUint64(40, true))
    start = Number(record.getBigUint64(48, true))
  }
  const list = await bytes(file, start, start + size)
  if (list.byteLength < size) throw broken
  const entries: Entry[] = []
  for (let at = 0, i = 0; i < count; i++) {
    if (at + 46 > list.byteLength || list.getUint32(at, true) !== 0x02014b50) throw broken
    const flags = list.getUint16(at + 8, true)
    const method = list.getUint16(at + 10, true)
    let packed = list.getUint32(at + 20, true)
    let full = list.getUint32(at + 24, true)
    const nameLength = list.getUint16(at + 28, true)
    const extraLength = list.getUint16(at + 30, true)
    let offset = list.getUint32(at + 42, true)
    const name = new TextDecoder().decode(new Uint8Array(list.buffer, at + 46, nameLength))
    const extraEnd = at + 46 + nameLength + extraLength
    for (let x = at + 46 + nameLength; x + 4 <= extraEnd; x += 4 + list.getUint16(x + 2, true)) {
      if (list.getUint16(x, true) !== 1) continue
      let field = x + 4
      const next = () => {
        field += 8
        return Number(list.getBigUint64(field - 8, true))
      }
      if (full === 0xffffffff) full = next()
      if (packed === 0xffffffff) packed = next()
      if (offset === 0xffffffff) offset = next()
    }
    at = extraEnd + list.getUint16(at + 32, true)
    if (name.endsWith('/')) continue
    entries.push({
      name,
      size: full,
      stream: () => unpack(file, name, { flags, method, packed, offset }),
    })
  }
  return entries
}

function unpack(
  file: Blob,
  name: string,
  { flags, method, packed, offset }: { flags: number; method: number; packed: number; offset: number },
): ReadableStream<Uint8Array<ArrayBuffer>> {
  if (flags & 1) throw new ImportError('This zip file has a password. Unpack it first and choose the files inside.')
  if (method !== 0 && method !== 8) throw new ImportError(`${name} is packed in a way that cannot be read here. Unpack the zip file first.`)
  // The local header repeats the name and can have other extras than the list.
  let source: ReadableStreamDefaultReader<Uint8Array<ArrayBuffer>>
  return new ReadableStream({
    async start() {
      const head = await bytes(file, offset, offset + 30)
      const from = offset + 30 + head.getUint16(26, true) + head.getUint16(28, true)
      const raw = file.slice(from, from + packed).stream()
      source = (method === 8 ? raw.pipeThrough(new DecompressionStream('deflate-raw')) : raw).getReader()
    },
    async pull(out) {
      const { done, value } = await source.read()
      if (done) out.close()
      else out.enqueue(value)
    },
    cancel: (reason) => source.cancel(reason),
  })
}

/** All files that were chosen, with zip files opened. */
export async function open(files: File[]): Promise<Entry[]> {
  const lists = await Promise.all(
    files.map(async (file): Promise<Entry[]> => {
      const start = await bytes(file, 0, 4)
      return start.byteLength === 4 && start.getUint32(0, true) === 0x04034b50
        ? unzip(file)
        : [{ name: file.name, size: file.size, stream: () => file.stream() }]
    }),
  )
  return lists.flat()
}

export const text = (entry: Entry) => new Response(entry.stream()).text()

/** The first part of a file, to see what it is. */
export async function beginning(entry: Entry, length = 2000): Promise<string> {
  const reader = entry.stream().getReader()
  const decoder = new TextDecoder()
  let got = ''
  while (got.length < length) {
    const { done, value } = await reader.read()
    if (done) break
    got += decoder.decode(value, { stream: true })
  }
  void reader.cancel()
  return got
}
