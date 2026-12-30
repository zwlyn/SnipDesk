# Windows manual regression (not executed here)
- F1, select scrolling content, click long capture: only Undo / Done / Cancel; no auto-scroll or generated wheel input.
- Scroll normally and continuously through a browser, Excel, a fixed-header table, and a PDF. Check the thumbnail and final image for gaps or repeated rows; compare against original source.
- Scroll nearly one viewport; check unique short overlaps. Jump more than a viewport: must not append unrelated content. Scroll back into overlap, then continue, without restarting.
- Hover cells, show a tooltip, cause loading changes; transient nonmatch should not pop a dialog. Do not accept an unresolved gap on Done unless explicitly confirmed.
- Undo one append, scroll back to previous viewport, then continue. Cancel restores original capture. Done returns to original toolbar and whole-image export.
- Verify compact controls near screen edges, annotation coordinate roundtrip, screenshot, MP4 and all other unchanged tools.
