export const IMAGE_MIME_BY_EXTENSION: Record<string, string> = {
  png: 'image/png',
  jpeg: 'image/jpeg',
  webp: 'image/webp',
  gif: 'image/gif',
  avif: 'image/avif',
  bmp: 'image/bmp',
  svg: 'image/svg+xml',
}

const IMAGE_EXTENSION_BY_MIME = new Map(Object.entries(IMAGE_MIME_BY_EXTENSION).map(([ext, mime]) => [mime, ext]))

export function getImageExtension(mime: string) {
  const type = mime.split(';', 1)[0].toLowerCase()
  return IMAGE_EXTENSION_BY_MIME.get(type) ?? /^image\/(\w+)$/.exec(type)?.[1]
}

export function bytesToBase64(bytes: Uint8Array): string {
  let binary = ''
  for (let i = 0; i < bytes.length; i += 0x8000) {
    binary += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  }
  return btoa(binary)
}

export function base64ToBytes(base64: string) {
  const binary = atob(base64)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i)
  return bytes
}

export async function dataUrlToBytes(dataUrl: string) {
  const comma = dataUrl.indexOf(',')
  if (comma < 0) throw new Error('图片数据格式无效')
  const header = dataUrl.slice(5, comma)
  const payload = dataUrl.slice(comma + 1)
  const ext = getImageExtension(header) ?? 'png'
  if (/;base64$/i.test(header)) return { ext, bytes: base64ToBytes(payload) }

  // 百分号转义可包含非 UTF-8 字节，直接解码到原始字节，避免 CSP 拦截 fetch(data:)。
  const bytes = new TextEncoder().encode(payload)
  let length = 0
  for (let i = 0; i < bytes.length; i++) {
    if (bytes[i] === 37 && i + 2 < bytes.length) {
      const hex = String.fromCharCode(bytes[i + 1], bytes[i + 2])
      if (/^[a-f\d]{2}$/i.test(hex)) {
        bytes[length++] = parseInt(hex, 16)
        i += 2
        continue
      }
    }
    bytes[length++] = bytes[i]
  }
  return { ext, bytes: bytes.subarray(0, length) }
}

export function bytesToDataUrl(bytes: Uint8Array, filePath: string): string {
  const ext = filePath.split('.').pop()?.toLowerCase() ?? 'png'
  const mime = ext === 'jpg' ? 'image/jpeg' : IMAGE_MIME_BY_EXTENSION[ext] ?? 'image/png'
  return `data:${mime};base64,${bytesToBase64(bytes)}`
}

export async function blobToDataUrl(blob: Blob, fallbackMime = 'application/octet-stream'): Promise<string> {
  return `data:${blob.type || fallbackMime};base64,${bytesToBase64(new Uint8Array(await blob.arrayBuffer()))}`
}

export function fileToDataUrl(file: File): Promise<string> {
  return blobToDataUrl(file, file.type || 'application/octet-stream')
}
