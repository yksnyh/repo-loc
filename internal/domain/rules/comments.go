package rules

// CommentRule defines how to count comment lines.
type CommentRule struct {
	LinePrefixes []string // e.g. //, #
	BlockStart   string   // e.g. /*, <!--
	BlockEnd     string   // e.g. */, -->
	HasBlock     bool
}

// Common rules
var (
	RuleCStyle = CommentRule{
		LinePrefixes: []string{"//"},
		BlockStart:   "/*",
		BlockEnd:     "*/",
		HasBlock:     true,
	}
	RuleXMLStyle = CommentRule{
		LinePrefixes: nil,
		BlockStart:   "<!--",
		BlockEnd:     "-->",
		HasBlock:     true,
	}
	RuleYAML = CommentRule{
		LinePrefixes: []string{"#"},
		HasBlock:     false,
	}
)
