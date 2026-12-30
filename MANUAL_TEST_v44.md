# Windows manual verification (not run in Linux)
- Open a long static page, start scrolling capture from its middle. Scroll upward several screens, then downward through captured content and beyond the initial page. Verify height grows only when extending the top/bottom and content is in original order.
- Repeat with a table with fixed header and footer. Verify both appear once; check for missing/duplicated rows.
- Add an arrow to the initial screenshot, prepend content and then move downward. Finish: the original toolbar returns at the last matched viewport. Scroll back to the original content and verify the arrow is still aligned. Save/copy/pin full original resolution.
- Undo after a prepend and after an append; return to the previous matched viewport to resume. Cancel returns to the original screenshot unchanged.
- Jump farther than the overlap allows in either direction; verify the document remains intact and reverse back to a match to continue. No automatic scrolling control.
- Regression: ordinary screenshot, live screen recording, MP4/audio, preferences, OCR and pins.
