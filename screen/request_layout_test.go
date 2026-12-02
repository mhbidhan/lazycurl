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
	if l.Request.W != minRequestWidth || l.Response.X != minRequestWidth {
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
	if l.Response.H < minResponseHeight {
		t.Fatalf("response height=%d", l.Response.H)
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
