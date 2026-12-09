// Copyright (c) Dropbox, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package riviera

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"

	"github.com/dropbox/dropbox-sdk-go-unofficial/v6/dropbox"
	"github.com/dropbox/dropbox-sdk-go-unofficial/v6/dropbox/async"
	"github.com/dropbox/dropbox-sdk-go-unofficial/v6/dropbox/auth"
)

// Client interface describes all routes in this namespace
type Client interface {
	// DownloadTransformOutput : Download the output of a completed
	// `get_transform_async` job. Pass the `output_handle` from the job's
	// `complete` result. The body is the produced file, and the
	// `Dropbox-API-Result` header describes it. A handle can only be redeemed
	// by the user who requested the transform, and only until its `expires_ts`;
	// after that this route fails with `expired_handle_error`, and the
	// transform has to be requested again. A handle that was never valid, or
	// that belongs to another user, fails with `user_error`.
	DownloadTransformOutput(arg *DownloadTransformOutputArgs) (res *DownloadTransformOutputResult, content io.ReadCloser, err error)
	// ExtractAsync : Asynchronous content extraction from a single file. One
	// route covers every Riviera extraction. Name the source file in
	// `file_id_or_url`, and say what to extract in `extract_type`, whose
	// variant carries that extraction's options: - `markdown`: a document,
	// converted to markdown that preserves its structure. - `text`: the plain
	// text of a document. - `ocr`: the text of an image or scanned PDF, plus
	// hOCR with per-word coordinates. - `transcript`: the timestamped
	// transcript of an audio or video file. - `keyframes`: one keyframe per
	// scene change in a video. The accepted formats and size limits differ per
	// extraction; see `ExtractType`. Formats the requested extraction does not
	// support fail with `unsupported_format_error`, and files over its size
	// limit fail with `limit_exceeded_error`. The result is not returned by
	// this route. Poll `extract_async/check` with the returned async job ID
	// until it reports `complete` or `failed`. A `complete` result is an
	// `ExtractResult` whose variant matches the requested `extract_type`.
	ExtractAsync(arg *ExtractArgs) (res *async.LaunchResultBase, err error)
	// ExtractAsyncCheck : Returns the status or result of specified
	// extract_async task.
	ExtractAsyncCheck(arg *async.PollArg) (res *ExtractAsyncCheckResult, err error)
	// GetKeyframesAsync : Deprecated: use `extractAsync` with `extract_type`
	// set to `ExtractType.keyframes` instead, which takes the same options.
	// This route will be turned off by December 31, 2026. Asynchronous
	// scene-change keyframe extraction for video files. Detects scene changes
	// in the source video and returns one representative keyframe per detected
	// scene, each tagged with its timestamp (seconds from the start of the
	// video) and scene-change score. Set `include_images = true` to also
	// receive each frame as a base64-encoded JPEG; when the field is omitted
	// the response carries keyframe metadata only. Supported video formats:
	// .3gp, .3gpp, .3gpp2, .asf, .avi, .dv, .flv, .m2t, .m2ts, .m4v, .mkv,
	// .mov, .mp4, .mpeg, .mpg, .mts, .mxf, .oggtheora, .ogv, .rm, .ts, .vob,
	// .webm, .wmv. Unsupported formats return an `unsupported_format_error`.
	// Limits: the source file must be at most 10 GB. To keep responses within
	// service limits the number of keyframes and the total image payload are
	// bounded; requests that would exceed these limits return a
	// `limit_exceeded_error` -- raise `scene_change_threshold` or set
	// `include_images = false` to stay within bounds.
	// Deprecated:
	GetKeyframesAsync(arg *GetKeyframesArgs) (res *async.LaunchResultBase, err error)
	// GetKeyframesAsyncCheck : Returns the status or result of specified
	// get_keyframes_async task.
	// Deprecated:
	GetKeyframesAsyncCheck(arg *async.PollArg) (res *GetKeyframesAsyncCheckResult, err error)
	// GetMarkdownAsync : Deprecated: use `extractAsync` with `extract_type` set
	// to `ExtractType.markdown` instead, which takes the same options. This
	// route will be turned off by December 31, 2026. Asynchronous
	// document-to-markdown conversion for supported file formats. Supported
	// formats: .binder, .csv, .docx, .eml, .htm, .html, .jpeg, .jpg, .paper,
	// .papert, .png, .pptx, .tif, .tiff, .xlsx, .gsheet, .ods, .pdf, .zip.
	// Files in other formats fail with
	// `MarkdownConversionApiV2Error.user_error`. Size limit: the source file
	// must be at most 50 MB. Larger files fail with
	// `MarkdownConversionApiV2Error.user_error`. The markdown is not returned
	// by this route. Poll `getMarkdownAsyncCheck` with the returned async job
	// ID until it reports `GetMarkdownAsyncCheckResult.complete` or
	// `GetMarkdownAsyncCheckResult.failed`.
	// Deprecated:
	GetMarkdownAsync(arg *GetMarkdownArgs) (res *async.LaunchResultBase, err error)
	// GetMarkdownAsyncCheck : Returns the status or result of specified
	// get_markdown_async task.
	// Deprecated:
	GetMarkdownAsyncCheck(arg *async.PollArg) (res *GetMarkdownAsyncCheckResult, err error)
	// GetMetadataAsync : Asynchronous file metadata extraction for supported
	// file formats. The kind of metadata returned depends on the file type: -
	// Image (EXIF) formats: .3fr, .arw, .avif, .bmp, .cr2, .cr3, .crw, .dcr,
	// .dcs, .dng, .erf, .gif, .heic, .j2c, .j2k, .jp2, .jpc, .jpeg, .jpf, .jpg,
	// .jpg2, .jpm, .jpx, .kdc, .mef, .mos, .mrw, .nef, .nrw, .orf, .pef, .png,
	// .ppm, .r3d, .raf, .rw2, .rwl, .sr2, .tga, .tif, .tiff, .wbmp, .web,
	// .webp, .x3f. - Audio/video (media) formats: .aac, .aif, .aiff, .flac,
	// .m4a, .m4r, .mp3, .oga, .ogg, .wav, .wma, .3gp, .3gpp, .3gpp2, .asf,
	// .avi, .dv, .flv, .m2t, .m2ts, .m4v, .mkv, .mov, .mp4, .mpeg, .mpg, .mts,
	// .mxf, .oggtheora, .ogv, .rm, .ts, .vob, .webm, .wmv. - PDF format: .pdf.
	// - MS Office formats: .docx, .pptx, .xlsx. Files in other formats fail
	// with `MetadataExtractionApiV2Error.user_error`. Size limits depend on the
	// kind of metadata being extracted: at most 200 MB for image (EXIF) files,
	// 100 GB for audio/video files, 500 MB for PDFs, and 288 MB for MS Office
	// files. Files over the limit for their kind fail with
	// `MetadataExtractionApiV2Error.user_error`. The metadata is not returned
	// by this route. Poll `getMetadataAsyncCheck` with the returned async job
	// ID until it reports `GetMetadataAsyncCheckResult.complete` or
	// `GetMetadataAsyncCheckResult.failed`.
	GetMetadataAsync(arg *GetMetadataArgs) (res *async.LaunchResultBase, err error)
	// GetMetadataAsyncCheck : Returns the status or result of specified
	// get_metadata_async task.
	GetMetadataAsyncCheck(arg *async.PollArg) (res *GetMetadataAsyncCheckResult, err error)
	// GetOcrAsync : Deprecated: use `extractAsync` with `extract_type` set to
	// `ExtractType.ocr` instead, which takes the same options. This route will
	// be turned off by December 31, 2026. Asynchronous OCR (optical character
	// recognition) text extraction for images and PDFs, including scanned /
	// non-text PDFs. Supported formats: - Image formats: .bmp, .gif, .heic,
	// .jpeg, .jpg, .png, .tif, .tiff, .webp. - PDF format: .pdf. Unsupported
	// formats return an `unsupported_format_error`. For the `url` variant only
	// Dropbox shared links are supported; external URLs return
	// `unsupported_format_error`. Text-based PDFs already carry a text layer,
	// so OCR is not run against them and the result is empty; use
	// `get_text_async` to read the embedded text layer of such a PDF. The
	// result carries the extracted words as plain text, plus the same content
	// as hOCR with per-word coordinates.
	// Deprecated:
	GetOcrAsync(arg *GetOcrArgs) (res *async.LaunchResultBase, err error)
	// GetOcrAsyncCheck : Returns the status or result of specified
	// get_ocr_async task.
	// Deprecated:
	GetOcrAsyncCheck(arg *async.PollArg) (res *GetOcrAsyncCheckResult, err error)
	// GetTextAsync : Deprecated: use `extractAsync` with `extract_type` set to
	// `ExtractType.text` instead, which takes the same options. This route will
	// be turned off by December 31, 2026. Asynchronous plain-text extraction
	// from documents. Supported formats include: - Word processing: .doc,
	// .docx, .docm, .rtf. - Presentations: .ppt, .pptx, .pptm. - Spreadsheets:
	// .xls, .xlsx, .xlsm. - PDF: .pdf. - Dropbox document types: .paper,
	// .papert, .binder, .gdoc, .gsheet, .gslides. - Plain text / subtitles:
	// .txt, .vtt. Unsupported formats return an `unsupported_format_error`. For
	// the `url` variant only Dropbox shared links are supported; external URLs
	// return `unsupported_format_error`.
	// Deprecated:
	GetTextAsync(arg *GetTextArgs) (res *async.LaunchResultBase, err error)
	// GetTextAsyncCheck : Returns the status or result of specified
	// get_text_async task.
	// Deprecated:
	GetTextAsyncCheck(arg *async.PollArg) (res *GetTextAsyncCheckResult, err error)
	// GetTranscriptAsync : Deprecated: use `extractAsync` with `extract_type`
	// set to `ExtractType.transcript` instead, which takes the same options.
	// This route will be turned off by December 31, 2026. Asynchronous
	// transcript generation for audio and video files. Supported audio formats:
	// .aac, .aif, .aiff, .flac, .m4a, .m4r, .mp3, .oga, .ogg, .wav, .wma.
	// Supported video formats: .3gp, .3gpp, .3gpp2, .asf, .avi, .dv, .flv,
	// .m2t, .m2ts, .m4v, .mkv, .mov, .mp4, .mpeg, .mpg, .mts, .mxf, .oggtheora,
	// .ogv, .rm, .ts, .vob, .webm, .wmv. Files in other formats fail with
	// `ContentApiV2Error.user_error`. Size limits: the source file must be at
	// most 10 GB and its audio track at most 1 hour in duration. Files
	// exceeding either limit fail with `ContentApiV2Error.user_error`. The
	// transcript is not returned by this route. Poll `getTranscriptAsyncCheck`
	// with the returned async job ID until it reports
	// `GetTranscriptAsyncCheckResult.complete` or
	// `GetTranscriptAsyncCheckResult.failed`.
	// Deprecated:
	GetTranscriptAsync(arg *GetTranscriptArgs) (res *async.LaunchResultBase, err error)
	// GetTranscriptAsyncCheck : Returns the status or result of specified
	// get_transcript_async task.
	// Deprecated:
	GetTranscriptAsyncCheck(arg *async.PollArg) (res *GetTranscriptAsyncCheckResult, err error)
	// GetTransformAsync : Asynchronous file transformation: produces a new file
	// from an existing one. One route covers many conversions. Name the source
	// file in `file_id_or_url`, say what you want back in `transform_type`, and
	// supply that type's options message if it needs one: - `pdf`: documents
	// and images, to PDF. - `html`: spreadsheets, to HTML, preserving the sheet
	// layout. - `image`: images and single document pages, to JPEG or PNG. -
	// `thumbnail`: any thumbnailable source, resized to a named size bucket. -
	// `image_pdf`: documents, to a page image rendered by way of PDF. -
	// `video_frame`: one still frame from a video, at a requested offset. The
	// accepted input formats differ per transform -- they are not one shared
	// list -- and each is the intersection of the source format with the
	// pipeline that transform uses: - `pdf` and `image_pdf`: word-processing,
	// presentation and spreadsheet documents (.doc, .docx, .ppt, .pptx, .xls,
	// .xlsx, .odt, .odp, .ods, .rtf, .epub, .gdoc, .gslides, .hwp, .ai, .eps,
	// .dwg among others). Images are not accepted. - `html`: spreadsheets only
	// -- .xls, .xlsm, .xlsx, .ods, .gsheet. This is the complete list. Note
	// that .csv and .txt are *not* accepted here. - `image`: the documents
	// above, plus .pdf and .html, plus the iWork and design formats .pages,
	// .key, .numbers, .sketch, .xd, .indd and .psd, plus .avif, .heic, .svg and
	// camera RAW, plus fonts (.otf, .ttf), plus video. Formats a browser can
	// already display (.bmp, .gif, .ico, .jpeg, .png, .tif, .tiff, .webp) are
	// not accepted; use `thumbnail` for those. - `thumbnail`: everything
	// `image` accepts, plus .bmp, .gif, .ico, .jpeg, .png, .tif, .tiff, .webp
	// and JPEG 2000. - `video_frame`: .3g2, .3gp, .3gpp, .3gpp2, .asf, .avi,
	// .dv, .flv, .m2t, .m2ts, .m4v, .mkv, .mov, .mp4, .mpeg, .mpg, .mts, .mxf,
	// .ogv, .rm, .ts, .vob, .webm, .wmv. This is the complete list. These lists
	// track Riviera's capability registry
	// (`dropbox/riviera/supported_types/previews_supported_types.yaml`), which
	// is generated and authoritative; treat it rather than this comment as the
	// final word. Formats the requested transform does not support fail with
	// `unsupported_format_error`. Options belonging to a different transform
	// type than the one requested fail with `invalid_options_error`. The
	// produced bytes are not returned by this route, and not by its `/check`
	// poll either. Poll `get_transform_async/check` with the returned async job
	// ID until it reports `complete` or `failed`; a `complete` result carries a
	// `TransformOutput` whose `output_handle` `download_transform_output`
	// exchanges for the bytes. Splitting retrieval out this way is what lets
	// the route return outputs larger than an async result can carry.
	GetTransformAsync(arg *TransformArgs) (res *async.LaunchResultBase, err error)
	// GetTransformAsyncCheck : Returns the status or result of specified
	// get_transform_async task.
	GetTransformAsyncCheck(arg *async.PollArg) (res *GetTransformAsyncCheckResult, err error)
}

// ContextClient interface describes all routes in this namespace with context support
type ContextClient interface {
	Client
	// DownloadTransformOutputContext : Download the output of a completed
	// `get_transform_async` job. Pass the `output_handle` from the job's
	// `complete` result. The body is the produced file, and the
	// `Dropbox-API-Result` header describes it. A handle can only be redeemed
	// by the user who requested the transform, and only until its `expires_ts`;
	// after that this route fails with `expired_handle_error`, and the
	// transform has to be requested again. A handle that was never valid, or
	// that belongs to another user, fails with `user_error`.
	DownloadTransformOutputContext(ctx context.Context, arg *DownloadTransformOutputArgs) (res *DownloadTransformOutputResult, content io.ReadCloser, err error)
	// ExtractAsyncContext : Asynchronous content extraction from a single file.
	// One route covers every Riviera extraction. Name the source file in
	// `file_id_or_url`, and say what to extract in `extract_type`, whose
	// variant carries that extraction's options: - `markdown`: a document,
	// converted to markdown that preserves its structure. - `text`: the plain
	// text of a document. - `ocr`: the text of an image or scanned PDF, plus
	// hOCR with per-word coordinates. - `transcript`: the timestamped
	// transcript of an audio or video file. - `keyframes`: one keyframe per
	// scene change in a video. The accepted formats and size limits differ per
	// extraction; see `ExtractType`. Formats the requested extraction does not
	// support fail with `unsupported_format_error`, and files over its size
	// limit fail with `limit_exceeded_error`. The result is not returned by
	// this route. Poll `extract_async/check` with the returned async job ID
	// until it reports `complete` or `failed`. A `complete` result is an
	// `ExtractResult` whose variant matches the requested `extract_type`.
	ExtractAsyncContext(ctx context.Context, arg *ExtractArgs) (res *async.LaunchResultBase, err error)
	// ExtractAsyncCheckContext : Returns the status or result of specified
	// extract_async task.
	ExtractAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *ExtractAsyncCheckResult, err error)
	// GetKeyframesAsyncContext : Deprecated: use `extractAsync` with
	// `extract_type` set to `ExtractType.keyframes` instead, which takes the
	// same options. This route will be turned off by December 31, 2026.
	// Asynchronous scene-change keyframe extraction for video files. Detects
	// scene changes in the source video and returns one representative keyframe
	// per detected scene, each tagged with its timestamp (seconds from the
	// start of the video) and scene-change score. Set `include_images = true`
	// to also receive each frame as a base64-encoded JPEG; when the field is
	// omitted the response carries keyframe metadata only. Supported video
	// formats: .3gp, .3gpp, .3gpp2, .asf, .avi, .dv, .flv, .m2t, .m2ts, .m4v,
	// .mkv, .mov, .mp4, .mpeg, .mpg, .mts, .mxf, .oggtheora, .ogv, .rm, .ts,
	// .vob, .webm, .wmv. Unsupported formats return an
	// `unsupported_format_error`. Limits: the source file must be at most 10
	// GB. To keep responses within service limits the number of keyframes and
	// the total image payload are bounded; requests that would exceed these
	// limits return a `limit_exceeded_error` -- raise `scene_change_threshold`
	// or set `include_images = false` to stay within bounds.
	// Deprecated:
	GetKeyframesAsyncContext(ctx context.Context, arg *GetKeyframesArgs) (res *async.LaunchResultBase, err error)
	// GetKeyframesAsyncCheckContext : Returns the status or result of specified
	// get_keyframes_async task.
	// Deprecated:
	GetKeyframesAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetKeyframesAsyncCheckResult, err error)
	// GetMarkdownAsyncContext : Deprecated: use `extractAsync` with
	// `extract_type` set to `ExtractType.markdown` instead, which takes the
	// same options. This route will be turned off by December 31, 2026.
	// Asynchronous document-to-markdown conversion for supported file formats.
	// Supported formats: .binder, .csv, .docx, .eml, .htm, .html, .jpeg, .jpg,
	// .paper, .papert, .png, .pptx, .tif, .tiff, .xlsx, .gsheet, .ods, .pdf,
	// .zip. Files in other formats fail with
	// `MarkdownConversionApiV2Error.user_error`. Size limit: the source file
	// must be at most 50 MB. Larger files fail with
	// `MarkdownConversionApiV2Error.user_error`. The markdown is not returned
	// by this route. Poll `getMarkdownAsyncCheck` with the returned async job
	// ID until it reports `GetMarkdownAsyncCheckResult.complete` or
	// `GetMarkdownAsyncCheckResult.failed`.
	// Deprecated:
	GetMarkdownAsyncContext(ctx context.Context, arg *GetMarkdownArgs) (res *async.LaunchResultBase, err error)
	// GetMarkdownAsyncCheckContext : Returns the status or result of specified
	// get_markdown_async task.
	// Deprecated:
	GetMarkdownAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetMarkdownAsyncCheckResult, err error)
	// GetMetadataAsyncContext : Asynchronous file metadata extraction for
	// supported file formats. The kind of metadata returned depends on the file
	// type: - Image (EXIF) formats: .3fr, .arw, .avif, .bmp, .cr2, .cr3, .crw,
	// .dcr, .dcs, .dng, .erf, .gif, .heic, .j2c, .j2k, .jp2, .jpc, .jpeg, .jpf,
	// .jpg, .jpg2, .jpm, .jpx, .kdc, .mef, .mos, .mrw, .nef, .nrw, .orf, .pef,
	// .png, .ppm, .r3d, .raf, .rw2, .rwl, .sr2, .tga, .tif, .tiff, .wbmp, .web,
	// .webp, .x3f. - Audio/video (media) formats: .aac, .aif, .aiff, .flac,
	// .m4a, .m4r, .mp3, .oga, .ogg, .wav, .wma, .3gp, .3gpp, .3gpp2, .asf,
	// .avi, .dv, .flv, .m2t, .m2ts, .m4v, .mkv, .mov, .mp4, .mpeg, .mpg, .mts,
	// .mxf, .oggtheora, .ogv, .rm, .ts, .vob, .webm, .wmv. - PDF format: .pdf.
	// - MS Office formats: .docx, .pptx, .xlsx. Files in other formats fail
	// with `MetadataExtractionApiV2Error.user_error`. Size limits depend on the
	// kind of metadata being extracted: at most 200 MB for image (EXIF) files,
	// 100 GB for audio/video files, 500 MB for PDFs, and 288 MB for MS Office
	// files. Files over the limit for their kind fail with
	// `MetadataExtractionApiV2Error.user_error`. The metadata is not returned
	// by this route. Poll `getMetadataAsyncCheck` with the returned async job
	// ID until it reports `GetMetadataAsyncCheckResult.complete` or
	// `GetMetadataAsyncCheckResult.failed`.
	GetMetadataAsyncContext(ctx context.Context, arg *GetMetadataArgs) (res *async.LaunchResultBase, err error)
	// GetMetadataAsyncCheckContext : Returns the status or result of specified
	// get_metadata_async task.
	GetMetadataAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetMetadataAsyncCheckResult, err error)
	// GetOcrAsyncContext : Deprecated: use `extractAsync` with `extract_type`
	// set to `ExtractType.ocr` instead, which takes the same options. This
	// route will be turned off by December 31, 2026. Asynchronous OCR (optical
	// character recognition) text extraction for images and PDFs, including
	// scanned / non-text PDFs. Supported formats: - Image formats: .bmp, .gif,
	// .heic, .jpeg, .jpg, .png, .tif, .tiff, .webp. - PDF format: .pdf.
	// Unsupported formats return an `unsupported_format_error`. For the `url`
	// variant only Dropbox shared links are supported; external URLs return
	// `unsupported_format_error`. Text-based PDFs already carry a text layer,
	// so OCR is not run against them and the result is empty; use
	// `get_text_async` to read the embedded text layer of such a PDF. The
	// result carries the extracted words as plain text, plus the same content
	// as hOCR with per-word coordinates.
	// Deprecated:
	GetOcrAsyncContext(ctx context.Context, arg *GetOcrArgs) (res *async.LaunchResultBase, err error)
	// GetOcrAsyncCheckContext : Returns the status or result of specified
	// get_ocr_async task.
	// Deprecated:
	GetOcrAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetOcrAsyncCheckResult, err error)
	// GetTextAsyncContext : Deprecated: use `extractAsync` with `extract_type`
	// set to `ExtractType.text` instead, which takes the same options. This
	// route will be turned off by December 31, 2026. Asynchronous plain-text
	// extraction from documents. Supported formats include: - Word processing:
	// .doc, .docx, .docm, .rtf. - Presentations: .ppt, .pptx, .pptm. -
	// Spreadsheets: .xls, .xlsx, .xlsm. - PDF: .pdf. - Dropbox document types:
	// .paper, .papert, .binder, .gdoc, .gsheet, .gslides. - Plain text /
	// subtitles: .txt, .vtt. Unsupported formats return an
	// `unsupported_format_error`. For the `url` variant only Dropbox shared
	// links are supported; external URLs return `unsupported_format_error`.
	// Deprecated:
	GetTextAsyncContext(ctx context.Context, arg *GetTextArgs) (res *async.LaunchResultBase, err error)
	// GetTextAsyncCheckContext : Returns the status or result of specified
	// get_text_async task.
	// Deprecated:
	GetTextAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetTextAsyncCheckResult, err error)
	// GetTranscriptAsyncContext : Deprecated: use `extractAsync` with
	// `extract_type` set to `ExtractType.transcript` instead, which takes the
	// same options. This route will be turned off by December 31, 2026.
	// Asynchronous transcript generation for audio and video files. Supported
	// audio formats: .aac, .aif, .aiff, .flac, .m4a, .m4r, .mp3, .oga, .ogg,
	// .wav, .wma. Supported video formats: .3gp, .3gpp, .3gpp2, .asf, .avi,
	// .dv, .flv, .m2t, .m2ts, .m4v, .mkv, .mov, .mp4, .mpeg, .mpg, .mts, .mxf,
	// .oggtheora, .ogv, .rm, .ts, .vob, .webm, .wmv. Files in other formats
	// fail with `ContentApiV2Error.user_error`. Size limits: the source file
	// must be at most 10 GB and its audio track at most 1 hour in duration.
	// Files exceeding either limit fail with `ContentApiV2Error.user_error`.
	// The transcript is not returned by this route. Poll
	// `getTranscriptAsyncCheck` with the returned async job ID until it reports
	// `GetTranscriptAsyncCheckResult.complete` or
	// `GetTranscriptAsyncCheckResult.failed`.
	// Deprecated:
	GetTranscriptAsyncContext(ctx context.Context, arg *GetTranscriptArgs) (res *async.LaunchResultBase, err error)
	// GetTranscriptAsyncCheckContext : Returns the status or result of
	// specified get_transcript_async task.
	// Deprecated:
	GetTranscriptAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetTranscriptAsyncCheckResult, err error)
	// GetTransformAsyncContext : Asynchronous file transformation: produces a
	// new file from an existing one. One route covers many conversions. Name
	// the source file in `file_id_or_url`, say what you want back in
	// `transform_type`, and supply that type's options message if it needs one:
	// - `pdf`: documents and images, to PDF. - `html`: spreadsheets, to HTML,
	// preserving the sheet layout. - `image`: images and single document pages,
	// to JPEG or PNG. - `thumbnail`: any thumbnailable source, resized to a
	// named size bucket. - `image_pdf`: documents, to a page image rendered by
	// way of PDF. - `video_frame`: one still frame from a video, at a requested
	// offset. The accepted input formats differ per transform -- they are not
	// one shared list -- and each is the intersection of the source format with
	// the pipeline that transform uses: - `pdf` and `image_pdf`:
	// word-processing, presentation and spreadsheet documents (.doc, .docx,
	// .ppt, .pptx, .xls, .xlsx, .odt, .odp, .ods, .rtf, .epub, .gdoc, .gslides,
	// .hwp, .ai, .eps, .dwg among others). Images are not accepted. - `html`:
	// spreadsheets only -- .xls, .xlsm, .xlsx, .ods, .gsheet. This is the
	// complete list. Note that .csv and .txt are *not* accepted here. -
	// `image`: the documents above, plus .pdf and .html, plus the iWork and
	// design formats .pages, .key, .numbers, .sketch, .xd, .indd and .psd, plus
	// .avif, .heic, .svg and camera RAW, plus fonts (.otf, .ttf), plus video.
	// Formats a browser can already display (.bmp, .gif, .ico, .jpeg, .png,
	// .tif, .tiff, .webp) are not accepted; use `thumbnail` for those. -
	// `thumbnail`: everything `image` accepts, plus .bmp, .gif, .ico, .jpeg,
	// .png, .tif, .tiff, .webp and JPEG 2000. - `video_frame`: .3g2, .3gp,
	// .3gpp, .3gpp2, .asf, .avi, .dv, .flv, .m2t, .m2ts, .m4v, .mkv, .mov,
	// .mp4, .mpeg, .mpg, .mts, .mxf, .ogv, .rm, .ts, .vob, .webm, .wmv. This is
	// the complete list. These lists track Riviera's capability registry
	// (`dropbox/riviera/supported_types/previews_supported_types.yaml`), which
	// is generated and authoritative; treat it rather than this comment as the
	// final word. Formats the requested transform does not support fail with
	// `unsupported_format_error`. Options belonging to a different transform
	// type than the one requested fail with `invalid_options_error`. The
	// produced bytes are not returned by this route, and not by its `/check`
	// poll either. Poll `get_transform_async/check` with the returned async job
	// ID until it reports `complete` or `failed`; a `complete` result carries a
	// `TransformOutput` whose `output_handle` `download_transform_output`
	// exchanges for the bytes. Splitting retrieval out this way is what lets
	// the route return outputs larger than an async result can carry.
	GetTransformAsyncContext(ctx context.Context, arg *TransformArgs) (res *async.LaunchResultBase, err error)
	// GetTransformAsyncCheckContext : Returns the status or result of specified
	// get_transform_async task.
	GetTransformAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetTransformAsyncCheckResult, err error)
}

type apiImpl dropbox.Context

// DownloadTransformOutputAPIError is an error-wrapper for the download_transform_output route
type DownloadTransformOutputAPIError struct {
	dropbox.APIError
	EndpointError *TransformApiV2Error `json:"error"`
}

// DownloadTransformOutputContext : Download the output of a completed
// `get_transform_async` job. Pass the `output_handle` from the job's `complete`
// result. The body is the produced file, and the `Dropbox-API-Result` header
// describes it. A handle can only be redeemed by the user who requested the
// transform, and only until its `expires_ts`; after that this route fails with
// `expired_handle_error`, and the transform has to be requested again. A handle
// that was never valid, or that belongs to another user, fails with
// `user_error`.
func (dbx *apiImpl) DownloadTransformOutputContext(ctx context.Context, arg *DownloadTransformOutputArgs) (res *DownloadTransformOutputResult, content io.ReadCloser, err error) {
	req := dropbox.Request{
		Host:         "content",
		Namespace:    "riviera",
		Route:        "download_transform_output",
		Auth:         "app, user",
		Style:        "download",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr DownloadTransformOutputAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	content = respBody
	return
}

func (dbx *apiImpl) DownloadTransformOutput(arg *DownloadTransformOutputArgs) (res *DownloadTransformOutputResult, content io.ReadCloser, err error) {
	return dbx.DownloadTransformOutputContext(context.Background(), arg)
}

// ExtractAsyncAPIError is an error-wrapper for the extract_async route
type ExtractAsyncAPIError struct {
	dropbox.APIError
	EndpointError struct{} `json:"error"`
}

// ExtractAsyncContext : Asynchronous content extraction from a single file. One
// route covers every Riviera extraction. Name the source file in
// `file_id_or_url`, and say what to extract in `extract_type`, whose variant
// carries that extraction's options: - `markdown`: a document, converted to
// markdown that preserves its structure. - `text`: the plain text of a
// document. - `ocr`: the text of an image or scanned PDF, plus hOCR with
// per-word coordinates. - `transcript`: the timestamped transcript of an audio
// or video file. - `keyframes`: one keyframe per scene change in a video. The
// accepted formats and size limits differ per extraction; see `ExtractType`.
// Formats the requested extraction does not support fail with
// `unsupported_format_error`, and files over its size limit fail with
// `limit_exceeded_error`. The result is not returned by this route. Poll
// `extract_async/check` with the returned async job ID until it reports
// `complete` or `failed`. A `complete` result is an `ExtractResult` whose
// variant matches the requested `extract_type`.
func (dbx *apiImpl) ExtractAsyncContext(ctx context.Context, arg *ExtractArgs) (res *async.LaunchResultBase, err error) {
	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "extract_async",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr ExtractAsyncAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) ExtractAsync(arg *ExtractArgs) (res *async.LaunchResultBase, err error) {
	return dbx.ExtractAsyncContext(context.Background(), arg)
}

// ExtractAsyncCheckAPIError is an error-wrapper for the extract_async/check route
type ExtractAsyncCheckAPIError struct {
	dropbox.APIError
	EndpointError *async.PollError `json:"error"`
}

// ExtractAsyncCheckContext : Returns the status or result of specified
// extract_async task.
func (dbx *apiImpl) ExtractAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *ExtractAsyncCheckResult, err error) {
	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "extract_async/check",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr ExtractAsyncCheckAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) ExtractAsyncCheck(arg *async.PollArg) (res *ExtractAsyncCheckResult, err error) {
	return dbx.ExtractAsyncCheckContext(context.Background(), arg)
}

// GetKeyframesAsyncAPIError is an error-wrapper for the get_keyframes_async route
type GetKeyframesAsyncAPIError struct {
	dropbox.APIError
	EndpointError struct{} `json:"error"`
}

// GetKeyframesAsyncContext : Deprecated: use `extractAsync` with `extract_type`
// set to `ExtractType.keyframes` instead, which takes the same options. This
// route will be turned off by December 31, 2026. Asynchronous scene-change
// keyframe extraction for video files. Detects scene changes in the source
// video and returns one representative keyframe per detected scene, each tagged
// with its timestamp (seconds from the start of the video) and scene-change
// score. Set `include_images = true` to also receive each frame as a
// base64-encoded JPEG; when the field is omitted the response carries keyframe
// metadata only. Supported video formats: .3gp, .3gpp, .3gpp2, .asf, .avi, .dv,
// .flv, .m2t, .m2ts, .m4v, .mkv, .mov, .mp4, .mpeg, .mpg, .mts, .mxf,
// .oggtheora, .ogv, .rm, .ts, .vob, .webm, .wmv. Unsupported formats return an
// `unsupported_format_error`. Limits: the source file must be at most 10 GB. To
// keep responses within service limits the number of keyframes and the total
// image payload are bounded; requests that would exceed these limits return a
// `limit_exceeded_error` -- raise `scene_change_threshold` or set
// `include_images = false` to stay within bounds.
// Deprecated:
func (dbx *apiImpl) GetKeyframesAsyncContext(ctx context.Context, arg *GetKeyframesArgs) (res *async.LaunchResultBase, err error) {
	log.Printf("WARNING: API `GetKeyframesAsync` is deprecated")

	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_keyframes_async",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetKeyframesAsyncAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetKeyframesAsync(arg *GetKeyframesArgs) (res *async.LaunchResultBase, err error) {
	return dbx.GetKeyframesAsyncContext(context.Background(), arg)
}

// GetKeyframesAsyncCheckAPIError is an error-wrapper for the get_keyframes_async/check route
type GetKeyframesAsyncCheckAPIError struct {
	dropbox.APIError
	EndpointError *async.PollError `json:"error"`
}

// GetKeyframesAsyncCheckContext : Returns the status or result of specified
// get_keyframes_async task.
// Deprecated:
func (dbx *apiImpl) GetKeyframesAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetKeyframesAsyncCheckResult, err error) {
	log.Printf("WARNING: API `GetKeyframesAsyncCheck` is deprecated")

	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_keyframes_async/check",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetKeyframesAsyncCheckAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetKeyframesAsyncCheck(arg *async.PollArg) (res *GetKeyframesAsyncCheckResult, err error) {
	return dbx.GetKeyframesAsyncCheckContext(context.Background(), arg)
}

// GetMarkdownAsyncAPIError is an error-wrapper for the get_markdown_async route
type GetMarkdownAsyncAPIError struct {
	dropbox.APIError
	EndpointError struct{} `json:"error"`
}

// GetMarkdownAsyncContext : Deprecated: use `extractAsync` with `extract_type`
// set to `ExtractType.markdown` instead, which takes the same options. This
// route will be turned off by December 31, 2026. Asynchronous
// document-to-markdown conversion for supported file formats. Supported
// formats: .binder, .csv, .docx, .eml, .htm, .html, .jpeg, .jpg, .paper,
// .papert, .png, .pptx, .tif, .tiff, .xlsx, .gsheet, .ods, .pdf, .zip. Files in
// other formats fail with `MarkdownConversionApiV2Error.user_error`. Size
// limit: the source file must be at most 50 MB. Larger files fail with
// `MarkdownConversionApiV2Error.user_error`. The markdown is not returned by
// this route. Poll `getMarkdownAsyncCheck` with the returned async job ID until
// it reports `GetMarkdownAsyncCheckResult.complete` or
// `GetMarkdownAsyncCheckResult.failed`.
// Deprecated:
func (dbx *apiImpl) GetMarkdownAsyncContext(ctx context.Context, arg *GetMarkdownArgs) (res *async.LaunchResultBase, err error) {
	log.Printf("WARNING: API `GetMarkdownAsync` is deprecated")

	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_markdown_async",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetMarkdownAsyncAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetMarkdownAsync(arg *GetMarkdownArgs) (res *async.LaunchResultBase, err error) {
	return dbx.GetMarkdownAsyncContext(context.Background(), arg)
}

// GetMarkdownAsyncCheckAPIError is an error-wrapper for the get_markdown_async/check route
type GetMarkdownAsyncCheckAPIError struct {
	dropbox.APIError
	EndpointError *async.PollError `json:"error"`
}

// GetMarkdownAsyncCheckContext : Returns the status or result of specified
// get_markdown_async task.
// Deprecated:
func (dbx *apiImpl) GetMarkdownAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetMarkdownAsyncCheckResult, err error) {
	log.Printf("WARNING: API `GetMarkdownAsyncCheck` is deprecated")

	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_markdown_async/check",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetMarkdownAsyncCheckAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetMarkdownAsyncCheck(arg *async.PollArg) (res *GetMarkdownAsyncCheckResult, err error) {
	return dbx.GetMarkdownAsyncCheckContext(context.Background(), arg)
}

// GetMetadataAsyncAPIError is an error-wrapper for the get_metadata_async route
type GetMetadataAsyncAPIError struct {
	dropbox.APIError
	EndpointError struct{} `json:"error"`
}

// GetMetadataAsyncContext : Asynchronous file metadata extraction for supported
// file formats. The kind of metadata returned depends on the file type: - Image
// (EXIF) formats: .3fr, .arw, .avif, .bmp, .cr2, .cr3, .crw, .dcr, .dcs, .dng,
// .erf, .gif, .heic, .j2c, .j2k, .jp2, .jpc, .jpeg, .jpf, .jpg, .jpg2, .jpm,
// .jpx, .kdc, .mef, .mos, .mrw, .nef, .nrw, .orf, .pef, .png, .ppm, .r3d, .raf,
// .rw2, .rwl, .sr2, .tga, .tif, .tiff, .wbmp, .web, .webp, .x3f. - Audio/video
// (media) formats: .aac, .aif, .aiff, .flac, .m4a, .m4r, .mp3, .oga, .ogg,
// .wav, .wma, .3gp, .3gpp, .3gpp2, .asf, .avi, .dv, .flv, .m2t, .m2ts, .m4v,
// .mkv, .mov, .mp4, .mpeg, .mpg, .mts, .mxf, .oggtheora, .ogv, .rm, .ts, .vob,
// .webm, .wmv. - PDF format: .pdf. - MS Office formats: .docx, .pptx, .xlsx.
// Files in other formats fail with `MetadataExtractionApiV2Error.user_error`.
// Size limits depend on the kind of metadata being extracted: at most 200 MB
// for image (EXIF) files, 100 GB for audio/video files, 500 MB for PDFs, and
// 288 MB for MS Office files. Files over the limit for their kind fail with
// `MetadataExtractionApiV2Error.user_error`. The metadata is not returned by
// this route. Poll `getMetadataAsyncCheck` with the returned async job ID until
// it reports `GetMetadataAsyncCheckResult.complete` or
// `GetMetadataAsyncCheckResult.failed`.
func (dbx *apiImpl) GetMetadataAsyncContext(ctx context.Context, arg *GetMetadataArgs) (res *async.LaunchResultBase, err error) {
	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_metadata_async",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetMetadataAsyncAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetMetadataAsync(arg *GetMetadataArgs) (res *async.LaunchResultBase, err error) {
	return dbx.GetMetadataAsyncContext(context.Background(), arg)
}

// GetMetadataAsyncCheckAPIError is an error-wrapper for the get_metadata_async/check route
type GetMetadataAsyncCheckAPIError struct {
	dropbox.APIError
	EndpointError *async.PollError `json:"error"`
}

// GetMetadataAsyncCheckContext : Returns the status or result of specified
// get_metadata_async task.
func (dbx *apiImpl) GetMetadataAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetMetadataAsyncCheckResult, err error) {
	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_metadata_async/check",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetMetadataAsyncCheckAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetMetadataAsyncCheck(arg *async.PollArg) (res *GetMetadataAsyncCheckResult, err error) {
	return dbx.GetMetadataAsyncCheckContext(context.Background(), arg)
}

// GetOcrAsyncAPIError is an error-wrapper for the get_ocr_async route
type GetOcrAsyncAPIError struct {
	dropbox.APIError
	EndpointError struct{} `json:"error"`
}

// GetOcrAsyncContext : Deprecated: use `extractAsync` with `extract_type` set
// to `ExtractType.ocr` instead, which takes the same options. This route will
// be turned off by December 31, 2026. Asynchronous OCR (optical character
// recognition) text extraction for images and PDFs, including scanned /
// non-text PDFs. Supported formats: - Image formats: .bmp, .gif, .heic, .jpeg,
// .jpg, .png, .tif, .tiff, .webp. - PDF format: .pdf. Unsupported formats
// return an `unsupported_format_error`. For the `url` variant only Dropbox
// shared links are supported; external URLs return `unsupported_format_error`.
// Text-based PDFs already carry a text layer, so OCR is not run against them
// and the result is empty; use `get_text_async` to read the embedded text layer
// of such a PDF. The result carries the extracted words as plain text, plus the
// same content as hOCR with per-word coordinates.
// Deprecated:
func (dbx *apiImpl) GetOcrAsyncContext(ctx context.Context, arg *GetOcrArgs) (res *async.LaunchResultBase, err error) {
	log.Printf("WARNING: API `GetOcrAsync` is deprecated")

	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_ocr_async",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetOcrAsyncAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetOcrAsync(arg *GetOcrArgs) (res *async.LaunchResultBase, err error) {
	return dbx.GetOcrAsyncContext(context.Background(), arg)
}

// GetOcrAsyncCheckAPIError is an error-wrapper for the get_ocr_async/check route
type GetOcrAsyncCheckAPIError struct {
	dropbox.APIError
	EndpointError *async.PollError `json:"error"`
}

// GetOcrAsyncCheckContext : Returns the status or result of specified
// get_ocr_async task.
// Deprecated:
func (dbx *apiImpl) GetOcrAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetOcrAsyncCheckResult, err error) {
	log.Printf("WARNING: API `GetOcrAsyncCheck` is deprecated")

	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_ocr_async/check",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetOcrAsyncCheckAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetOcrAsyncCheck(arg *async.PollArg) (res *GetOcrAsyncCheckResult, err error) {
	return dbx.GetOcrAsyncCheckContext(context.Background(), arg)
}

// GetTextAsyncAPIError is an error-wrapper for the get_text_async route
type GetTextAsyncAPIError struct {
	dropbox.APIError
	EndpointError struct{} `json:"error"`
}

// GetTextAsyncContext : Deprecated: use `extractAsync` with `extract_type` set
// to `ExtractType.text` instead, which takes the same options. This route will
// be turned off by December 31, 2026. Asynchronous plain-text extraction from
// documents. Supported formats include: - Word processing: .doc, .docx, .docm,
// .rtf. - Presentations: .ppt, .pptx, .pptm. - Spreadsheets: .xls, .xlsx,
// .xlsm. - PDF: .pdf. - Dropbox document types: .paper, .papert, .binder,
// .gdoc, .gsheet, .gslides. - Plain text / subtitles: .txt, .vtt. Unsupported
// formats return an `unsupported_format_error`. For the `url` variant only
// Dropbox shared links are supported; external URLs return
// `unsupported_format_error`.
// Deprecated:
func (dbx *apiImpl) GetTextAsyncContext(ctx context.Context, arg *GetTextArgs) (res *async.LaunchResultBase, err error) {
	log.Printf("WARNING: API `GetTextAsync` is deprecated")

	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_text_async",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetTextAsyncAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetTextAsync(arg *GetTextArgs) (res *async.LaunchResultBase, err error) {
	return dbx.GetTextAsyncContext(context.Background(), arg)
}

// GetTextAsyncCheckAPIError is an error-wrapper for the get_text_async/check route
type GetTextAsyncCheckAPIError struct {
	dropbox.APIError
	EndpointError *async.PollError `json:"error"`
}

// GetTextAsyncCheckContext : Returns the status or result of specified
// get_text_async task.
// Deprecated:
func (dbx *apiImpl) GetTextAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetTextAsyncCheckResult, err error) {
	log.Printf("WARNING: API `GetTextAsyncCheck` is deprecated")

	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_text_async/check",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetTextAsyncCheckAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetTextAsyncCheck(arg *async.PollArg) (res *GetTextAsyncCheckResult, err error) {
	return dbx.GetTextAsyncCheckContext(context.Background(), arg)
}

// GetTranscriptAsyncAPIError is an error-wrapper for the get_transcript_async route
type GetTranscriptAsyncAPIError struct {
	dropbox.APIError
	EndpointError struct{} `json:"error"`
}

// GetTranscriptAsyncContext : Deprecated: use `extractAsync` with
// `extract_type` set to `ExtractType.transcript` instead, which takes the same
// options. This route will be turned off by December 31, 2026. Asynchronous
// transcript generation for audio and video files. Supported audio formats:
// .aac, .aif, .aiff, .flac, .m4a, .m4r, .mp3, .oga, .ogg, .wav, .wma. Supported
// video formats: .3gp, .3gpp, .3gpp2, .asf, .avi, .dv, .flv, .m2t, .m2ts, .m4v,
// .mkv, .mov, .mp4, .mpeg, .mpg, .mts, .mxf, .oggtheora, .ogv, .rm, .ts, .vob,
// .webm, .wmv. Files in other formats fail with `ContentApiV2Error.user_error`.
// Size limits: the source file must be at most 10 GB and its audio track at
// most 1 hour in duration. Files exceeding either limit fail with
// `ContentApiV2Error.user_error`. The transcript is not returned by this route.
// Poll `getTranscriptAsyncCheck` with the returned async job ID until it
// reports `GetTranscriptAsyncCheckResult.complete` or
// `GetTranscriptAsyncCheckResult.failed`.
// Deprecated:
func (dbx *apiImpl) GetTranscriptAsyncContext(ctx context.Context, arg *GetTranscriptArgs) (res *async.LaunchResultBase, err error) {
	log.Printf("WARNING: API `GetTranscriptAsync` is deprecated")

	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_transcript_async",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetTranscriptAsyncAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetTranscriptAsync(arg *GetTranscriptArgs) (res *async.LaunchResultBase, err error) {
	return dbx.GetTranscriptAsyncContext(context.Background(), arg)
}

// GetTranscriptAsyncCheckAPIError is an error-wrapper for the get_transcript_async/check route
type GetTranscriptAsyncCheckAPIError struct {
	dropbox.APIError
	EndpointError *async.PollError `json:"error"`
}

// GetTranscriptAsyncCheckContext : Returns the status or result of specified
// get_transcript_async task.
// Deprecated:
func (dbx *apiImpl) GetTranscriptAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetTranscriptAsyncCheckResult, err error) {
	log.Printf("WARNING: API `GetTranscriptAsyncCheck` is deprecated")

	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_transcript_async/check",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetTranscriptAsyncCheckAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetTranscriptAsyncCheck(arg *async.PollArg) (res *GetTranscriptAsyncCheckResult, err error) {
	return dbx.GetTranscriptAsyncCheckContext(context.Background(), arg)
}

// GetTransformAsyncAPIError is an error-wrapper for the get_transform_async route
type GetTransformAsyncAPIError struct {
	dropbox.APIError
	EndpointError struct{} `json:"error"`
}

// GetTransformAsyncContext : Asynchronous file transformation: produces a new
// file from an existing one. One route covers many conversions. Name the source
// file in `file_id_or_url`, say what you want back in `transform_type`, and
// supply that type's options message if it needs one: - `pdf`: documents and
// images, to PDF. - `html`: spreadsheets, to HTML, preserving the sheet layout.
// - `image`: images and single document pages, to JPEG or PNG. - `thumbnail`:
// any thumbnailable source, resized to a named size bucket. - `image_pdf`:
// documents, to a page image rendered by way of PDF. - `video_frame`: one still
// frame from a video, at a requested offset. The accepted input formats differ
// per transform -- they are not one shared list -- and each is the intersection
// of the source format with the pipeline that transform uses: - `pdf` and
// `image_pdf`: word-processing, presentation and spreadsheet documents (.doc,
// .docx, .ppt, .pptx, .xls, .xlsx, .odt, .odp, .ods, .rtf, .epub, .gdoc,
// .gslides, .hwp, .ai, .eps, .dwg among others). Images are not accepted. -
// `html`: spreadsheets only -- .xls, .xlsm, .xlsx, .ods, .gsheet. This is the
// complete list. Note that .csv and .txt are *not* accepted here. - `image`:
// the documents above, plus .pdf and .html, plus the iWork and design formats
// .pages, .key, .numbers, .sketch, .xd, .indd and .psd, plus .avif, .heic, .svg
// and camera RAW, plus fonts (.otf, .ttf), plus video. Formats a browser can
// already display (.bmp, .gif, .ico, .jpeg, .png, .tif, .tiff, .webp) are not
// accepted; use `thumbnail` for those. - `thumbnail`: everything `image`
// accepts, plus .bmp, .gif, .ico, .jpeg, .png, .tif, .tiff, .webp and JPEG
// 2000. - `video_frame`: .3g2, .3gp, .3gpp, .3gpp2, .asf, .avi, .dv, .flv,
// .m2t, .m2ts, .m4v, .mkv, .mov, .mp4, .mpeg, .mpg, .mts, .mxf, .ogv, .rm, .ts,
// .vob, .webm, .wmv. This is the complete list. These lists track Riviera's
// capability registry
// (`dropbox/riviera/supported_types/previews_supported_types.yaml`), which is
// generated and authoritative; treat it rather than this comment as the final
// word. Formats the requested transform does not support fail with
// `unsupported_format_error`. Options belonging to a different transform type
// than the one requested fail with `invalid_options_error`. The produced bytes
// are not returned by this route, and not by its `/check` poll either. Poll
// `get_transform_async/check` with the returned async job ID until it reports
// `complete` or `failed`; a `complete` result carries a `TransformOutput` whose
// `output_handle` `download_transform_output` exchanges for the bytes.
// Splitting retrieval out this way is what lets the route return outputs larger
// than an async result can carry.
func (dbx *apiImpl) GetTransformAsyncContext(ctx context.Context, arg *TransformArgs) (res *async.LaunchResultBase, err error) {
	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_transform_async",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetTransformAsyncAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetTransformAsync(arg *TransformArgs) (res *async.LaunchResultBase, err error) {
	return dbx.GetTransformAsyncContext(context.Background(), arg)
}

// GetTransformAsyncCheckAPIError is an error-wrapper for the get_transform_async/check route
type GetTransformAsyncCheckAPIError struct {
	dropbox.APIError
	EndpointError *async.PollError `json:"error"`
}

// GetTransformAsyncCheckContext : Returns the status or result of specified
// get_transform_async task.
func (dbx *apiImpl) GetTransformAsyncCheckContext(ctx context.Context, arg *async.PollArg) (res *GetTransformAsyncCheckResult, err error) {
	req := dropbox.Request{
		Host:         "api",
		Namespace:    "riviera",
		Route:        "get_transform_async/check",
		Auth:         "app, user",
		Style:        "rpc",
		Arg:          arg,
		ExtraHeaders: nil,
	}

	var resp []byte
	var respBody io.ReadCloser
	resp, respBody, err = (*dropbox.Context)(dbx).ExecuteContext(ctx, req, nil)
	if err != nil {
		var appErr GetTransformAsyncCheckAPIError
		err = auth.ParseError(err, &appErr)
		if errors.Is(err, &appErr) {
			err = appErr
		}
		return
	}

	err = json.Unmarshal(resp, &res)
	if err != nil {
		return
	}

	_ = respBody
	return
}

func (dbx *apiImpl) GetTransformAsyncCheck(arg *async.PollArg) (res *GetTransformAsyncCheckResult, err error) {
	return dbx.GetTransformAsyncCheckContext(context.Background(), arg)
}

// NewContext returns a ContextClient implementation for this namespace
func NewContext(c dropbox.Config) ContextClient {
	ctx := apiImpl(dropbox.NewContext(c))
	return &ctx
}

// New returns a Client implementation for this namespace
func New(c dropbox.Config) Client {
	return NewContext(c)
}
