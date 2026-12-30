# SnipDesk 43.0 — manual scrolling improvements

Portable Windows x64 application. No new runtime dependency. Existing settings retained.

## Scrolling capture
- F1 → select the scrolling content → click the scrolling icon.
- Manual wheel scrolling is immediately available; automatic scrolling and synthetic wheel input have been removed. Control strip aligns to the right edge, prefers outside the selection, and has compact fallback layouts. The preview is shown when space permits.
- Samples changed viewports at a requested 50 ms timer interval, without waiting for two identical frames. Verified overlap advances the document; short, unique overlaps can be accepted with stricter evidence. Temporary nonmatches are retried without moving the last successful anchor. Done checks the last viewport; unresolved gaps still require explicit confirmation to keep a partial result.
- Done returns to the original screenshot HWND and selection, without a separate result editor or an extra Edit step. Scroll the long image in place with the wheel in move mode, Shift+wheel when drawing, PgUp/PgDn, Home/End, or click the narrow scroll track. The selection cannot be resized after stitching.
- The original annotation toolbar and undo/redo remain available across viewport changes. Save/copy/pin exports the whole image at native resolution. OCR reads the current viewport; recording and new scrolling capture are disabled while reviewing a stitched image.
- Cancel during acquisition restores the original screenshot. Full-screen acquisition still requires space outside the captured region for the controls, to avoid contaminating the stitch. Existing annotations remain at their original coordinates in the first viewport (not tracked to scrolling page elements).

## Screen recording
- The normal 20-slot annotation strip remains at the ordinary capture toolbar anchor whenever screen space permits; disabled tools retain their exact slots. Options use the usual side and renderer, without a permanent empty row.
- A separate draggable recorder control window provides microphone, pause, finish, discard, desktop mode, and clear. It is placed outside both the selection and annotation strip where possible. Full-screen recordings may include the controls as previously requested.
- MP4 H.264/AAC, existing 24-hour code limit, segmented recording, microphone AGC and native capture exclusion remain unchanged.
- Save success closes the capture; discard returns to it. No additional runtime dependency.

## Verification
See TEST_RESULTS_v43.txt for actual test output. Windows GUI and native tests have not been executed in this Linux environment.

See MANUAL_TEST_v43.md for interactive regression checklist.
