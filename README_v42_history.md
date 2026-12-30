# SnipDesk 42.0 — unified capture interaction

Portable Windows x64 application. No new runtime dependency. Existing settings retained.

## Scrolling capture
- F1 → select the scrolling content → click the scrolling icon.
- Manual wheel scrolling is immediately available; Auto scroll is optional. Control strip aligns to the right edge, prefers outside the selection, and has compact fallback layouts. The preview is shown when space permits.
- Done waits for the last viewport to settle; uncertain matches still require explicit confirmation to keep a partial result.
- Done returns to the original screenshot HWND and selection, without a separate result editor or an extra Edit step. Scroll the long image in place with the wheel in move mode, Shift+wheel when drawing, PgUp/PgDn, Home/End, or click the narrow scroll track. The selection cannot be resized after stitching.
- The original annotation toolbar and undo/redo remain available across viewport changes. Save/copy/pin exports the whole image at native resolution. OCR reads the current viewport; recording and new scrolling capture are disabled while reviewing a stitched image.
- Cancel during acquisition restores the original screenshot. Full-screen acquisition still requires space outside the captured region for the controls, to avoid contaminating the stitch. Existing annotations remain at their original coordinates in the first viewport (not tracked to scrolling page elements).

## Screen recording
- The normal 20-slot annotation strip remains at the ordinary capture toolbar anchor whenever screen space permits; disabled tools retain their exact slots. Options use the usual side and renderer, without a permanent empty row.
- A separate draggable recorder control window provides microphone, pause, finish, discard, desktop mode, and clear. It is placed outside both the selection and annotation strip where possible. Full-screen recordings may include the controls as previously requested.
- MP4 H.264/AAC, existing 24-hour code limit, segmented recording, microphone AGC and native capture exclusion remain unchanged.
- Save success closes the capture; discard returns to it. No additional runtime dependency.

## Verification
145 portable top-level tests passed (sample supplied for OCR geometry and real screenshot stitching), Go race test passed. Windows x64 app and test binary cross-compiled, go vet -unsafeptr=false passed. Windows GUI and native tests have not been executed in this Linux environment.

See MANUAL_TEST_v42.md for interactive regression checklist.
