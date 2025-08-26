package main

import (
	qt "github.com/mappu/miqt/qt6"
	"os"
)

var (
	font       *qt.QFont
	fontfamily = "Inconsolata"
)

func main() {
	qt.NewQApplication(os.Args)
	window := qt.NewQMainWindow2()
	window.SetWindowTitle("Code Editor")
	font = qt.NewQFont6(fontfamily, 12)

	window.SetCentralWidget(New_CodeEdit(window).QWidget)
	window.ShowMaximized()
	qt.QApplication_Exec()
}
