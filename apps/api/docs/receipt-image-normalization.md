# Receipt image normalization

`internal/platform/receiptimage.Normalize` prepares new finance files for storage. It returns the stored bytes, filename, media type, and SHA-256 digest. Callers must validate submitted input checksums before this operation. Retry fingerprints must describe the original input.

The package accepts JPEG, PNG, and PDF signatures. PDFs retain identical bytes. PDF validation does not include document parsing, malware detection, or content sanitization.

## Image processing

1. Check the input byte limit and cancellation.
2. Read image dimensions before allocating decoded pixels.
3. Check dimensions and the estimated working memory.
4. Acquire the process-wide decoding slot without waiting.
5. Read bounded EXIF orientation metadata and decode the complete image.
6. Apply orientation through an image view without another full-resolution pixel buffer.
7. Resize without upscaling to a longest edge of 1,920 pixels.
8. Encode opaque pixels as JPEG at quality 80. Encode transparent pixels as PNG.
9. Check the output limit and cancellation. Calculate the stored digest.

The output contains no copied EXIF, GPS, comments, or other source metadata. An image always passes through an encoder. A larger encoded result does not cause a fallback to the input bytes.

Image filenames use the output extension and contain at most 255 UTF-8 bytes. The truncation preserves complete Unicode characters. This also satisfies the existing database limit of 255 characters. Callers retain their existing filename sanitization before this operation. PDF filenames remain unchanged.

All eight EXIF orientations apply to JPEG APP1 and PNG eXIf metadata. The parser reads only the first TIFF directory. It never follows directory chains or thumbnail pointers. Recognized malformed orientation metadata causes rejection. Each EXIF payload can contain at most 65,536 bytes.

## Resource limits

- The caller supplies the input and output byte limit. A non-positive value selects 10 MiB.
- Each image edge can contain at most 16,384 pixels.
- The image can contain at most 24,000,000 pixels.
- One image normalization can decode at a time in each API process. Additional requests receive `ErrBusy`.
- The estimated working memory cannot exceed 128 MiB.

The 128 MiB ceiling reserves 64 MiB for the runtime and other work in the smallest deployed API service, which permits 192 MiB. The all-in-one service permits 256 MiB. These deployment limits remain unchanged. Large images can fail memory admission even when their dimensions pass the pixel limit.

The memory estimate includes padded source pixels, destination pixels, the input bytes, twice the encoded byte limit, and a 16 MiB codec allowance. Source pixels reserve eight bytes each. Progressive JPEG adds sixteen bytes per source pixel for coefficient buffers. Interlaced PNG adds eight bytes per source pixel for intermediate pass buffers. These allowances reduce the accepted resolution for those formats. The dimension ceiling does not guarantee memory admission.

The estimate bounds admitted work. It is not a Go heap limit or a claim about total process memory. Other requests, caller-owned buffers, garbage awaiting collection, and runtime overhead remain outside this operation. The concurrency slot applies independently to each API process.

The resize uses `golang.org/x/image/draw` at `v0.25.0`. `ApproxBiLinear` avoids full-resolution intermediate buffers. Installed source defines this interpolation API and its allocation behavior.

## Errors and cancellation

`ErrInvalidImage` identifies malformed images or orientation metadata. `ErrUnsupportedType` identifies unsupported signatures. `ErrTooLarge` identifies byte, dimension, pixel, or memory limits. `ErrBusy` identifies an occupied decoding slot.

Callers can use `errors.Is` for these errors. Context errors retain their standard identity. The package checks cancellation between CPU phases and during output writes. Standard decoders cannot stop during a single decode operation. They remain subject to the admitted resource limits.

## Verification

Run:

```bash
env GOWORK=off go -C /tmp/manova-falak-1313/apps/api test -race -count=1 ./internal/platform/receiptimage
```

Tests use real encoded image fixtures. They cover orientation, transparency, metadata removal, malformed inputs, dimension checks, memory admission, output limits, cancellation, and concurrent admission. Legacy files remain outside this package until a caller explicitly submits them for normalization.
