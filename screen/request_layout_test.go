package screen

import "testing"

func TestComputeRequestLayoutWide(t *testing.T) {
	l := computeRequestLayout(120, 20)
	if l.TopStacked || l.BottomStacked {
		t.Fatalf("unexpected stacking: top=%v bottom=%v", l.TopStacked, l.BottomStacked)
	}
	if l.Method.W != 18 || l.Method.H != topRowHeight {
		t.Fatalf("method=%+v", l.Method)
	}
	if l.URL.X != l.Method.W+requestDividerWidth || l.URL.W != 120-l.Method.W-requestDividerWidth {
		t.Fatalf("url=%+v", l.URL)
	}
	if l.Request.W != l.Response.W || l.Request.W+l.Response.W != 120 || l.Response.X != l.Request.W {
		t.Fatalf("request=%+v response=%+v", l.Request, l.Response)
	}
	if l.Request.Y != topRowHeight || l.Response.H != 20-topRowHeight {
		t.Fatalf("request=%+v response=%+v", l.Request, l.Response)
	}
}

func TestComputeRequestLayoutMethodWidthCaps(t *testing.T) {
	l := computeRequestLayout(70, 20)
	if l.Method.W != methodMinWidth {
		t.Fatalf("method=%d, want %d", l.Method.W, methodMinWidth)
	}
	l = computeRequestLayout(100, 20)
	if l.Method.W != methodMaxWidth {
		t.Fatalf("method=%d, want %d", l.Method.W, methodMaxWidth)
	}
}

func TestComputeRequestLayoutStacksNarrowTop(t *testing.T) {
	l := computeRequestLayout(34, 20)
	if !l.TopStacked {
		t.Fatal("top should stack below 35 columns")
	}
	if l.Method.W != 34 || l.URL.W != 34 {
		t.Fatalf("method=%+v url=%+v", l.Method, l.URL)
	}
	if l.Method.H+l.URL.H != stackedTopHeight || l.URL.Y != l.Method.H {
		t.Fatalf("method=%+v url=%+v", l.Method, l.URL)
	}
}

func TestComputeRequestLayoutStacksNarrowBottom(t *testing.T) {
	l := computeRequestLayout(60, 20)
	if l.TopStacked {
		t.Fatal("top should stay horizontal at 60 columns")
	}
	if !l.BottomStacked {
		t.Fatal("bottom should stack below 82 columns")
	}
	if l.Request.W != 60 || l.Response.W != 60 {
		t.Fatalf("request=%+v response=%+v", l.Request, l.Response)
	}
	if l.Request.Y != topRowHeight || l.Response.Y != l.Request.Y+l.Request.H {
		t.Fatalf("request=%+v response=%+v", l.Request, l.Response)
	}
	if l.Request.H+l.Response.H != 17 || l.Request.H != 17/2 || l.Response.H != 17-17/2 {
		t.Fatalf("request=%+v response=%+v", l.Request, l.Response)
	}
}

func TestComputeRequestLayoutTinySizesStayInBounds(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {2, 1}, {30, 1}, {33, 2}, {34, 2}, {120, 2}, {82, 5}} {
		l := computeRequestLayout(size[0], size[1])
		rects := []Rect{l.Top, l.Method, l.URL, l.Request, l.Response}
		for _, r := range rects {
			if r.X < 0 || r.Y < 0 || r.W < 0 || r.H < 0 {
				t.Fatalf("%v produced negative rect %+v", size, r)
			}
			if r.X+r.W > size[0] || r.Y+r.H > size[1] {
				t.Fatalf("%v rect %+v exceeds bounds", size, r)
			}
		}
		if l.Top.Y+l.Top.H > size[1] || l.Request.Y+l.Request.H > size[1] || l.Response.Y+l.Response.H > size[1] {
			t.Fatalf("%v heights overflow: %+v", size, l)
		}
	}
}

func TestComputeRequestLayoutStackedFocusedHeight(t *testing.T) {
	const width = 60
	const bottomHeight = 17

	base := computeRequestLayout(width, topRowHeight+bottomHeight, NoActiveSection)
	if base.Request.H != bottomHeight/2 || base.Response.H != bottomHeight-base.Request.H {
		t.Fatalf("unfocused split=%+v", base)
	}

	req := computeRequestLayout(width, topRowHeight+bottomHeight, SectionRequest)
	if req.Request.H != bottomHeight*4/5 || req.Response.H != bottomHeight-req.Request.H {
		t.Fatalf("request focus=%+v", req)
	}

	resp := computeRequestLayout(width, topRowHeight+bottomHeight, SectionResponse)
	if resp.Response.H != bottomHeight*4/5 || resp.Request.H != bottomHeight-resp.Response.H {
		t.Fatalf("response focus=%+v", resp)
	}

	other := computeRequestLayout(width, topRowHeight+bottomHeight, SectionMethod)
	if other.Request.H != base.Request.H || other.Response.H != base.Response.H {
		t.Fatalf("non-request focus changed split=%+v", other)
	}

	horizontal := computeRequestLayout(horizontalSplitWidth, topRowHeight+bottomHeight, SectionRequest)
	if horizontal.BottomStacked || horizontal.Request.W != horizontal.Response.W {
		t.Fatalf("focus changed horizontal split=%+v", horizontal)
	}
}
