export const maxSide = 1024;
export const maxBytes = 512 * 1024;
const jpegQuality = 0.85;
const minQuality = 0.4;

function toBlob(canvas: HTMLCanvasElement, type: string, quality: number): Promise<Blob | null> {
  return new Promise((resolve) => canvas.toBlob(resolve, type, quality));
}

export async function compressImage(file: Blob): Promise<Blob> {
  const bitmap = await createImageBitmap(file);
  const scale = Math.min(1, maxSide / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(1, Math.round(bitmap.width * scale));
  canvas.height = Math.max(1, Math.round(bitmap.height * scale));
  canvas.getContext('2d')?.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close();
  for (let quality = jpegQuality; quality >= minQuality; quality -= 0.15) {
    let blob = await toBlob(canvas, 'image/webp', quality);
    if (blob === null || blob.type !== 'image/webp') {
      blob = await toBlob(canvas, 'image/jpeg', quality);
    }
    if (blob !== null && blob.size <= maxBytes) {
      return blob;
    }
  }
  throw new Error('The picture is too large even after compressing');
}
