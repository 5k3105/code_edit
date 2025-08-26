package main

import (
	qt "github.com/mappu/miqt/qt6"
	"strings"
)

type GolangHighlighter struct {
	*qt.QSyntaxHighlighter
	allWords                []string
	highlightingRules       []HighlightingRule
	regexpQuotesAndComment  *qt.QRegularExpression
	keywordFormat           *qt.QTextCharFormat
	identFormat             *qt.QTextCharFormat
	functionFormat          *qt.QTextCharFormat
	numberFormat            *qt.QTextCharFormat
	quotesFormat            *qt.QTextCharFormat
	singleLineCommentFormat *qt.QTextCharFormat
	multiLineCommentFormat  *qt.QTextCharFormat
}

type HighlightingRule struct {
	pattern *qt.QRegularExpression
	format  *qt.QTextCharFormat
}

const (
	STATE_BACKQUOTES         = 0x04
	STATE_SINGLELINE_COMMENT = 0x08
	STATE_MULTILINE_COMMENT  = 0x10
)

func New_GolangHighlighter(document *qt.QTextDocument) *GolangHighlighter {
	gh := &GolangHighlighter{
		QSyntaxHighlighter:      qt.NewQSyntaxHighlighter2(document),
		keywordFormat:           qt.NewQTextCharFormat(),
		identFormat:             qt.NewQTextCharFormat(),
		functionFormat:          qt.NewQTextCharFormat(),
		numberFormat:            qt.NewQTextCharFormat(),
		quotesFormat:            qt.NewQTextCharFormat(),
		singleLineCommentFormat: qt.NewQTextCharFormat(),
		multiLineCommentFormat:  qt.NewQTextCharFormat(),
	}

	gh.keywordFormat.SetForeground(qt.NewQBrush12(qt.DarkBlue, qt.SolidPattern))
	/// gh.keywordFormat.SetFontWeight(30)
	gh.identFormat.SetForeground(qt.NewQBrush12(qt.DarkBlue, qt.SolidPattern))
	gh.functionFormat.SetForeground(qt.NewQBrush12(qt.Blue, qt.SolidPattern))
	gh.numberFormat.SetForeground(qt.NewQBrush12(qt.DarkMagenta, qt.SolidPattern))
	gh.quotesFormat.SetForeground(qt.NewQBrush12(qt.DarkGreen, qt.SolidPattern))
	gh.singleLineCommentFormat.SetForeground(qt.NewQBrush12(qt.DarkCyan, qt.SolidPattern))
	gh.multiLineCommentFormat.SetForeground(qt.NewQBrush12(qt.DarkCyan, qt.SolidPattern))

	var words []string
	rule := HighlightingRule{}
	highlightingRules := []HighlightingRule{}

	/// number
	rule.pattern = qt.NewQRegularExpression2(`(\b|\.)([0-9]+|0[xX][0-9a-fA-F]+|0[0-7]+)(\.[0-9]+)?([eE][+-]?[0-9]+i?)?\b`)

	rule.format = gh.numberFormat
	highlightingRules = append(highlightingRules, rule)

	/// function
	rule.pattern = qt.NewQRegularExpression2(`\b[a-zA-Z_][a-zA-Z0-9_]+\s*(?=\()`)
	rule.format = gh.functionFormat
	highlightingRules = append(highlightingRules, rule)

	/// ident
	ident := `bool|byte|complex64|complex128|float32|float64|int8|int16|int32|int64|string|uint8|uint16|uint32|uint64|` +
		`int|uint|uintptr|true|false|iota|nil|append|cap|close|closed|complex|copy|imag|len|make|new|panic|print|println|` +
		`real|recover`
	rule.pattern = qt.NewQRegularExpression2(`\b(` + ident + `)\b`)
	rule.format = gh.identFormat
	highlightingRules = append(highlightingRules, rule)

	words = strings.Split(ident, `|`)
	gh.allWords = append(gh.allWords, words...)

	/// keyword
	keyword := `break|default|func|interface|select|case|defer|go|map|struct|chan|else|goto|package|switch|` +
		`const|fallthrough|if|range|type|continue|for|import|return|var`
	rule.pattern = qt.NewQRegularExpression2(`\b(` + keyword + `)\b`)
	rule.format = gh.keywordFormat
	highlightingRules = append(highlightingRules, rule)

	words = strings.Split(keyword, `|`)
	gh.allWords = append(gh.allWords, words...)

	gh.highlightingRules = highlightingRules

	/// quotes and comment
	gh.regexpQuotesAndComment = qt.NewQRegularExpression2("//|\\\"|'|`|/\\*")

	gh.OnHighlightBlock(gh.highlightBlock)

	return gh
}

func (gh *GolangHighlighter) highlightBlock(text string) {
	startPos := 0
	endPos := len(text)
	gh.SetCurrentBlockState(0)
	startPos, endPos, cont := gh.highlightPreBlock(text, startPos, endPos)
	if cont {
		return
	}

	/// keyword and func
	for _, rule := range gh.highlightingRules {
		expression := qt.NewQRegularExpression3(rule.pattern)
		matches := expression.GlobalMatch2(text, int64(startPos))
		for matches.HasNext() {
			match := matches.Next()
			start := int(match.CapturedStart())
			length := int(match.CapturedLength())
			gh.SetFormat(start, length, rule.format)
		}
	}

	/// quote and comment
	for {
		match := gh.regexpQuotesAndComment.Match2(text, int64(startPos))
		if !match.HasMatch() {
			return
		}

		startPos = int(match.CapturedStart())
		cap := match.Captured()

		if (cap == "\"") || (cap == "'") || (cap == "`") {
			endPos = gh.findQuotesEndPos(text, startPos+1, cap)

			if endPos == -1 {
				/// multiline
				gh.SetFormat(startPos, len(text)-startPos, gh.quotesFormat)
				if cap == "`" {
					gh.SetCurrentBlockState(STATE_BACKQUOTES)
				}
				return
			} else {
				endPos += 1
				gh.SetFormat(startPos, endPos-startPos, gh.quotesFormat)
				startPos = endPos
			}
		} else if cap == "//" {
			gh.SetFormat(startPos, len(text)-startPos, gh.singleLineCommentFormat)
			if strings.HasSuffix(text, "\\") {
				gh.SetCurrentBlockState(STATE_SINGLELINE_COMMENT)
			}
			return
		} else if cap == "/*" {
			endPos = strings.Index(text[startPos+2:], "*/")
			if endPos == -1 {
				/// multiline
				gh.SetFormat(startPos, len(text)-startPos, gh.multiLineCommentFormat)
				gh.SetCurrentBlockState(STATE_MULTILINE_COMMENT)
				return
			} else {
				endPos += 2
				gh.SetFormat(startPos, endPos-startPos, gh.multiLineCommentFormat)
				startPos = endPos
			}
		}
	}
}

func (gh *GolangHighlighter) highlightPreBlock(text string, startPos int, endPos int) (int, int, bool) {
	state := gh.PreviousBlockState()
	if state == -1 {
		state = 0
	}

	if state == STATE_BACKQUOTES {
		endPos = gh.findQuotesEndPos(text, startPos, "`")

		if endPos == -1 {
			gh.SetFormat(0, len(text), gh.quotesFormat)
			gh.SetCurrentBlockState(STATE_BACKQUOTES)
			return startPos, endPos, true
		} else {
			endPos += 1
			gh.SetFormat(0, endPos-startPos, gh.quotesFormat)
			startPos = endPos
		}
	} else if state == STATE_MULTILINE_COMMENT {
		endPos = strings.Index(text[startPos:], "*/")
		if endPos == -1 {
			gh.SetFormat(0, len(text), gh.multiLineCommentFormat)
			gh.SetCurrentBlockState(gh.PreviousBlockState())
			return startPos, endPos, true
		} else {
			endPos += 2
			gh.SetFormat(0, endPos-startPos, gh.multiLineCommentFormat)
			startPos = endPos
		}
	} else if state == STATE_SINGLELINE_COMMENT {
		gh.SetFormat(0, len(text), gh.singleLineCommentFormat)
		if strings.HasSuffix(text, "\\") {
			gh.SetCurrentBlockState(STATE_SINGLELINE_COMMENT)
		}
		return startPos, endPos, true
	}
	return startPos, endPos, false
}

func (gh *GolangHighlighter) findQuotesEndPos(text string, startPos int, endChar string) int {
	for pos := startPos; pos < len(text); pos++ {
		if string(text[pos]) == endChar {
			return pos
		} else if string(text[pos]) == `\` && endChar != "`" {
			pos++
		}
	}
	return -1
}
