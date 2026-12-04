// Keep these maps in sync with supportedImageTypes / supportedVideoTypes in
// apps/api/internal/services/upload.go — the API rejects anything missing.
export const IMAGE_TYPES: Record<string, string> = {
  'image/jpeg': '.jpg',
  'image/png': '.png',
  'image/webp': '.webp',
  'image/gif': '.gif',
  'image/avif': '.avif',
  'image/bmp': '.bmp',
  'image/heic': '.heic',
  'image/heif': '.heif',
  'image/tiff': '.tiff',
};

export const VIDEO_TYPES: Record<string, string> = {
  'video/mp4': '.mp4',
  'video/quicktime': '.mov',
  'video/webm': '.webm',
  'video/x-matroska': '.mkv',
  'video/x-msvideo': '.avi',
  'video/mpeg': '.mpeg',
  'video/3gpp': '.3gp',
  'video/ogg': '.ogv',
  'video/x-m4v': '.m4v',
};

export const ALLOWED_TYPES = new Set([
  ...Object.keys(IMAGE_TYPES),
  ...Object.keys(VIDEO_TYPES),
]);

export const ACCEPT = [
  ...ALLOWED_TYPES,
  ...Object.values(IMAGE_TYPES),
  ...Object.values(VIDEO_TYPES),
].join(',');

const EXT_TO_TYPE: Record<string, string> = Object.fromEntries(
  Object.entries({ ...IMAGE_TYPES, ...VIDEO_TYPES }).map(([mime, ext]) => [
    ext.slice(1),
    mime,
  ])
);

// Browsers often report "" or application/octet-stream for less common
// formats (MKV, HEIC, 3GP…), so fall back to the file extension whenever
// the reported type isn't one we accept.
export function resolveContentType(file: File): string | null {
  if (ALLOWED_TYPES.has(file.type)) return file.type;
  const dot = file.name.lastIndexOf('.');
  if (dot < 0) return null;
  return EXT_TO_TYPE[file.name.slice(dot + 1).toLowerCase()] ?? null;
}
