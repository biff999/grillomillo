// Maximum edge length of the avatar sent to the backend. The backend normalizes
// again (square, scale, JPEG), but preparing it here keeps uploads small and
// lets the browser decode formats Go can't, such as HEIC photos in Safari.
const SIZE = 512

/**
 * Cuts the square (sx, sy, side) in image pixels out of img and encodes it as
 * a JPEG of at most SIZE×SIZE.
 */
export function cropToJpeg(img: HTMLImageElement, sx: number, sy: number, side: number): Promise<Blob> {
  const out = Math.max(1, Math.round(Math.min(side, SIZE)))

  const canvas = document.createElement('canvas')
  canvas.width = out
  canvas.height = out
  const ctx = canvas.getContext('2d')!
  ctx.fillStyle = '#fff' // JPEG has no alpha
  ctx.fillRect(0, 0, out, out)
  ctx.imageSmoothingQuality = 'high'
  ctx.drawImage(img, sx, sy, side, side, 0, 0, out, out)

  return new Promise((resolve, reject) => {
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error('encoding failed'))), 'image/jpeg', 0.9)
  })
}
