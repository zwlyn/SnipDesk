# SnipDesk 45.0 — refined capture UI and scrolling recovery

Portable Windows x64 application. No new runtime dependency. Existing settings retained.

## Scrolling capture
- F1 → select the scrolling content → click the scrolling icon.
- Manual wheel scrolling works in either direction, including repeated reversals; automatic scrolling and synthetic wheel input have been removed. Control strip aligns to the right edge, prefers outside the selection, and has compact fallback layouts. The preview is shown when space permits.
- Samples changed viewports at a requested 50 ms timer interval, without waiting for two identical frames. Verified overlap moves the anchor, prepends or appends only new rows, and does not duplicate rows when traversing previously captured content; short, unique overlaps can be accepted with stricter evidence. Temporary nonmatches are retried without moving the last successful anchor. A jump back to known content can re-anchor only after unique document-wide row matching and full-body verification. Acquisition undo and its snapshot buffers were removed; the strip has only Done and Cancel. Done waits for a brief stable viewport and checks the last frame; unresolved gaps still require explicit confirmation to keep a partial result.
- Done returns to the original screenshot HWND and selection, without a separate result editor or an extra Edit step. Scroll the long image in place with the wheel in move mode, Shift+wheel when drawing, PgUp/PgDn, Home/End, or click the narrow scroll track. The selection cannot be resized after stitching.
- The original annotation toolbar and undo/redo remain available across viewport changes. Save/copy/pin exports the whole image at native resolution. OCR reads the current viewport; recording and new scrolling capture are disabled while reviewing a stitched image.
- Cancel during acquisition restores the original screenshot. Full-screen acquisition still requires space outside the captured region for the controls, to avoid contaminating the stitch. Existing annotations remain at their original first-viewport document coordinates even when rows are prepended. Done shows the last verified viewport; annotations are not tracked to moving page elements.

## Screen recording
- The normal 20-slot annotation strip remains at the ordinary capture toolbar anchor whenever screen space permits; disabled tools retain their exact slots. Options use the usual side and renderer, without a permanent empty row.
- A separate draggable recorder control window provides microphone, pause, finish, discard, desktop mode, and clear. It is placed outside both the selection and annotation strip where possible. Full-screen recordings may include the controls as previously requested.
- MP4 H.264/AAC, existing 24-hour code limit, segmented recording, microphone AGC and native capture exclusion remain unchanged.
- Save success closes the capture; discard returns to it. No additional runtime dependency.

## Appearance
- Shared native-resolution icons and rounded button surfaces, regular UI font weights, ClearType natural quality for opaque UI, grayscale antialiasing for exported text. Screenshot and recording toolbars retain their original slot order and location. Recorder and preference navigation icons use precomputed vector alpha masters and premultiplied blending. Watermark buttons use the shared style; scroll controls scale with target monitor DPI where space permits.

## Verification
See TEST_RESULTS_v45.txt for actual test output. Windows GUI and native tests have not been executed in this Linux environment.

See MANUAL_TEST_v45.md for interactive regression checklist.
