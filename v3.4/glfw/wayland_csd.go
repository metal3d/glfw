package glfw

/*
#include <GLFW/glfw3.h>
*/
import "C"

// Resize edges for RequestWindowResize, matching the xdg_toplevel resize edge
// values used by the Wayland backend.
const (
	ResizeEdgeNone        = 0
	ResizeEdgeTop         = 1
	ResizeEdgeBottom      = 2
	ResizeEdgeLeft        = 4
	ResizeEdgeRight       = 8
	ResizeEdgeTopLeft     = 5
	ResizeEdgeBottomLeft  = 6
	ResizeEdgeTopRight    = 9
	ResizeEdgeBottomRight = 10
)

// RequestWindowMove asks the compositor to start an interactive window move.
// It uses the serial of the last pointer press, so it must be called from a
// pointer handler. Wayland only; it does nothing on X11.
func (w *Window) RequestWindowMove() {
	C.glfwWaylandMoveWindow(w.data)
}

// RequestWindowResize asks the compositor to start an interactive window
// resize from the given edges (a bitwise OR of the ResizeEdge constants).
// Wayland only; it does nothing on X11.
func (w *Window) RequestWindowResize(edges int) {
	C.glfwWaylandResizeWindow(w.data, C.int(edges))
}

// Tiled edges, matching the xdg_toplevel values.
const (
	TiledEdgeTop    = 1
	TiledEdgeBottom = 2
	TiledEdgeLeft   = 4
	TiledEdgeRight  = 8
)

// TiledEdges returns the edges the window is tiled against (a bitwise OR of
// the TiledEdge constants), or 0 when the window is floating. Wayland only.
func (w *Window) TiledEdges() int {
	return int(C.glfwWaylandTiledEdges(w.data))
}

// SetWindowGeometry tells the compositor which part of the surface is the
// visible window. Coordinates are surface-local pixels. Wayland only.
func (w *Window) SetWindowGeometry(x, y, width, height int) {
	C.glfwWaylandSetWindowGeometry(w.data, C.int(x), C.int(y), C.int(width), C.int(height))
}

// SetInputRegion restricts pointer input to the given rectangle of the surface,
// so clicks on a transparent margin go through to the window below.
func (w *Window) SetInputRegion(x, y, width, height int) {
	C.glfwWaylandSetInputRegion(w.data, C.int(x), C.int(y), C.int(width), C.int(height))
}
