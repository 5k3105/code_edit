package main

import (
	qt "github.com/mappu/miqt/qt6"
	"strconv"
)

type CodeEdit struct {
	*qt.QPlainTextEdit
	line_area           *qt.QWidget
	line_hilight        *qt.QBrush
	line_area_bg        *qt.QBrush
	line_area_fontcolor *qt.QColor
}

func New_CodeEdit(window *qt.QMainWindow) *CodeEdit {
	editor := qt.NewQPlainTextEdit(window.QWidget)
	doc := qt.NewQTextDocument()
	doc.SetDefaultFont(font)
	doc.SetIndentWidth(10.0)
	doc.SetDocumentLayout(qt.NewQPlainTextDocumentLayout(doc).QAbstractTextDocumentLayout)
	editor.SetDocument(doc)
	_ = New_GolangHighlighter(editor.Document())

	editor.SetLineWrapMode(qt.QPlainTextEdit__NoWrap)
	editor.SetTabStopDistance(editor.TabStopDistance() / 2)
	editor.SetFont(font)
	editor.SetAutoFillBackground(true)
	editor.SetStyleSheet("QTextEdit{selection-background-color: #e1f4eb;}")

	line_area := qt.NewQWidget(editor.QWidget)
	codeedit := &CodeEdit{
		QPlainTextEdit: editor,
		line_area:      line_area,
	}
	codeedit.set_colors()

	codeedit.OnPaintEvent(codeedit.paint_event)
	line_area.OnPaintEvent(codeedit.line_paintevent)
	codeedit.OnWheelEvent(codeedit.wheel_event)

	codeedit.OnCursorPositionChanged(codeedit.cursor_position_changed)
	codeedit.OnBlockCountChanged(codeedit.block_count_changed)
	codeedit.OnUpdateRequest(codeedit.update_line_area)
	codeedit.OnResizeEvent(codeedit.resize_event)
	//codeedit.OnSizeHint(codeedit.size_hint)
	codeedit.update_viewport()

	return codeedit
}

func (editor *CodeEdit) ui(window *qt.QMainWindow) *qt.QHBoxLayout {
	hlayout := qt.NewQHBoxLayout2()
	return hlayout
}

func (editor *CodeEdit) wheel_event(super func(e *qt.QWheelEvent), e *qt.QWheelEvent) {
	if e.Modifiers() == qt.ControlModifier {
		if e.AngleDelta().Y() > 0 {
			editor.ZoomIn() /// ZoomInWithRange(int)
		} else {
			editor.ZoomOut()
		}
	} else {
		super(e) /// editor.WheelEventDefault(e)
	}
	editor.update_viewport()
}

func (editor *CodeEdit) set_colors() {
	color := qt.NewQColor6("e5e5e5")
	editor.line_area_fontcolor = color
	color.SetAlpha(40)
	editor.line_hilight = qt.NewQBrush11(color, qt.SolidPattern)
	pal := editor.line_area.Palette()
	pal.SetColor2(qt.QPalette__Window, color)
	editor.line_area.SetPalette(pal)
}

func (editor *CodeEdit) paint_event(super func(e *qt.QPaintEvent), e *qt.QPaintEvent) { /// line hilight
	painter := qt.NewQPainter2(editor.Viewport().QPaintDevice)
	defer painter.Delete()

	painter.SetRenderHint2(qt.QPainter__Antialiasing, true)

	rect := editor.CursorRect2()
	rect.SetX(0)
	rect.SetWidth(editor.Viewport().Width())
	painter.FillRect3(rect, editor.line_hilight)
	super(e) // editor.PaintEventDefault(event)

}

func (editor *CodeEdit) line_paintevent(super func(e *qt.QPaintEvent), e *qt.QPaintEvent) { /// line numbers
	painter := qt.NewQPainter2(editor.line_area.QPaintDevice)
	//painter.FillRect3(event.Rect(), editor.line_area_bg)

	block_ := editor.FirstVisibleBlock()
	block := &block_
	blockNumber := block.BlockNumber()
	///	top := int(editor.BlockBoundingGeometry(block).Translated(editor.ContentOffset()).Top())
	bbg := editor.BlockBoundingGeometry(block)
	cof := editor.ContentOffset()
	tr := bbg.TranslatedWithQPointF(&cof)
	top := int(tr.Top())

	///	bottom := top + int(editor.BlockBoundingRect(block).Height())
	ebbh := editor.BlockBoundingRect(block)
	bottom := top + int(ebbh.Height())

	var pos *qt.QRect
	painter.SetPen(editor.line_area_fontcolor)
	painter.SetFont(editor.Font())

	for ; block.IsValid() && top <= e.Rect().Bottom(); blockNumber++ {
		if block.IsVisible() && bottom >= e.Rect().Top() {
			number := strconv.Itoa(blockNumber + 1)
			p := []string{"0000", "000", "00", "0", "", "", "", "", ""}[len(number)]
			number = p + number

			pos = qt.NewQRect4(0, top, editor.line_area.Width(), editor.FontMetrics().Height())
			boundingrect := painter.BoundingRect2(pos, int(qt.AlignRight), number) //Qt__AlignHCenter
			painter.DrawText10(pos, int(qt.AlignRight), number, boundingrect)
		}
		block = block.Next()
		top = bottom
		ebbr := editor.BlockBoundingRect(block)
		bottom = top + int(ebbr.Height())
	}
	super(e) /// editor.line_area.PaintEventDefault(event)
	painter.Delete()
}

/*
/// functions for in-document numbering
/// connect( this, SIGNAL( cursorPositionChanged() ), viewport(), SLOT( update() ) );

func (editor *CodeEdit) setCurrentColumn(column int) {
	point := qt.NewQPoint2(column, editor.currentLine())
	editor.setCursorPosition(point)
}

func (editor *CodeEdit) setCursorPosition(pos *qt.QPoint) {
	block := editor.Document().FindBlockByLineNumber(pos.Y())
	var position int
	if pos.X() < block.Length() {
		position = pos.X()
	}
	position += block.Position()
	cursor := editor.TextCursor()
	cursor.SetPosition(position, qt.QTextCursor__MoveAnchor)
	editor.SetTextCursor(cursor)
}

func (editor *CodeEdit) setCurrentLine(line int) {
	point := qt.NewQPoint2(editor.currentColumn(), line)
	editor.setCursorPosition(point)
}

func (editor *CodeEdit) currentLine() int {
	return editor.cursorPosition().Y()
}

func (editor *CodeEdit) currentColumn() int {
	return editor.cursorPosition().X()
}

func (editor *CodeEdit) cursorPosition() *qt.QPoint {
	cursor := editor.TextCursor()
	point := qt.NewQPoint()
	if !cursor.IsNull() {
		point.SetX(cursor.PositionInBlock())
		point.SetY(cursor.BlockNumber())
	}
	return point
}

func (editor *CodeEdit) cursor_position_changed() {
	//if editor.currentColumn() < 7 {
	//	editor.setCurrentColumn(7)
	//}

	editor.Viewport().Update()
}

*/

func (editor *CodeEdit) cursor_position_changed() {
	editor.Viewport().Update()
}

/*
func (editor *CodeEdit) size_hint() *qt.QSize {
	size := qt.NewQSize2(editor.line_area_width(), 0)
	return size
}
*/

func (editor *CodeEdit) block_count_changed(newBlockCount int) {
	editor.update_viewport()
}

func (editor *CodeEdit) update_viewport() {
	editor.SetViewportMargins(editor.line_area_width(), 0, 0, 0)
}

func (editor *CodeEdit) line_area_width() int {
	digits, max := 1, 1
	if editor.BlockCount() > max {
		max = editor.BlockCount()
	}
	for ; max >= 10; digits++ {
		max /= 10
	}
	space := 50 + editor.line_area.FontMetrics().HorizontalAdvance3("9", 1)*digits
	return space
}

func (editor *CodeEdit) update_line_area(rect *qt.QRect, dy int) {
	line_area := editor.line_area
	if dy > 0 {
		line_area.Scroll(0, dy)
	} else {
		line_area.Update2(0, rect.Y(), line_area.Width(), rect.Height())
	}
	if rect.Contains(editor.Viewport().Rect()) { //, true) {
		editor.update_viewport()
	}
}

func (editor *CodeEdit) resize_event(super func(e *qt.QResizeEvent), e *qt.QResizeEvent) {
	super(e) /// editor.ResizeEventDefault(event)
	cr := editor.ContentsRect()
	newrec := qt.NewQRect4(cr.Left(), cr.Top(), editor.line_area_width(), cr.Height())
	editor.line_area.SetGeometryWithGeometry(newrec)
}
