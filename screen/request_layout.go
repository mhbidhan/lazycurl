package screen

const (
	requestDividerWidth  = 1
	methodMinWidth       = 14
	methodMaxWidth       = 18
	urlMinWidth          = 20
	topRowHeight         = 3
	stackedTopHeight     = 6
	horizontalSplitWidth = 82
)

// Rect is a rectangle in request-panel coordinates.
type Rect struct {
	X, Y, W, H int
}

type requestLayout struct {
	Top           Rect
	Method        Rect
	URL           Rect
	Request       Rect
	Response      Rect
	TopStacked    bool
	BottomStacked bool
}

// computeRequestLayout turns the space left after the explorer split into
// rectangles for the four request-panel chromes. It is pure so the geometry can
// be tested without a terminal.
func computeRequestLayout(width, height int, focused ...RequestSection) requestLayout {
	w, h := max(width, 1), max(height, 1)
	focusedSection := NoActiveSection
	if len(focused) > 0 {
		focusedSection = focused[0]
	}

	topStacked := w < methodMinWidth+urlMinWidth+requestDividerWidth
	topHeight := topRowHeight
	if topStacked {
		topHeight = stackedTopHeight
	}
	if topHeight > h {
		topHeight = h
	}
	if topHeight >= h && h > 1 {
		topHeight = h - 1
	}
	if topHeight < 1 {
		topHeight = 1
	}

	bottomY := topHeight
	bottomHeight := h - topHeight
	if bottomHeight < 1 && h > 1 {
		bottomHeight = 1
		bottomY = h - 1
		topHeight = bottomY
	}

	layout := requestLayout{
		Top:           Rect{X: 0, Y: 0, W: w, H: topHeight},
		TopStacked:    topStacked,
		BottomStacked: w < horizontalSplitWidth,
	}

	if topStacked {
		if topHeight < 2 {
			layout.Method = Rect{X: 0, Y: 0, W: w, H: topHeight}
			layout.URL = Rect{X: 0, Y: topHeight, W: w, H: 0}
		} else {
			methodHeight := max(topHeight/2, 1)
			urlHeight := topHeight - methodHeight
			layout.Method = Rect{X: 0, Y: 0, W: w, H: methodHeight}
			layout.URL = Rect{X: 0, Y: methodHeight, W: w, H: urlHeight}
		}
	} else {
		methodWidth := max(methodMinWidth, min(w/5, methodMaxWidth))
		if methodWidth >= w {
			methodWidth = max(w-1, 1)
		}
		urlWidth := w - methodWidth - requestDividerWidth
		if urlWidth < 1 {
			urlWidth = 1
			methodWidth = max(w-urlWidth-requestDividerWidth, 1)
		}
		layout.Method = Rect{X: 0, Y: 0, W: methodWidth, H: topHeight}
		layout.URL = Rect{X: methodWidth + requestDividerWidth, Y: 0, W: urlWidth, H: topHeight}
	}

	if bottomHeight <= 0 {
		return layout
	}

	if layout.BottomStacked {
		if bottomHeight < 2 {
			layout.Request = Rect{X: 0, Y: bottomY, W: w, H: bottomHeight}
			layout.Response = Rect{X: 0, Y: bottomY + bottomHeight, W: w, H: 0}
		} else {
			requestHeight := bottomHeight / 2
			responseHeight := bottomHeight - requestHeight
			if focusedSection == SectionRequest {
				requestHeight = bottomHeight * 4 / 5
				responseHeight = bottomHeight - requestHeight
			} else if focusedSection == SectionResponse {
				responseHeight = bottomHeight * 4 / 5
				requestHeight = bottomHeight - responseHeight
			}
			layout.Request = Rect{X: 0, Y: bottomY, W: w, H: requestHeight}
			layout.Response = Rect{X: 0, Y: bottomY + requestHeight, W: w, H: responseHeight}
		}
	} else {
		requestWidth := w / 2
		responseWidth := w - requestWidth
		layout.Request = Rect{X: 0, Y: bottomY, W: requestWidth, H: bottomHeight}
		layout.Response = Rect{X: requestWidth, Y: bottomY, W: responseWidth, H: bottomHeight}
	}

	return layout
}
