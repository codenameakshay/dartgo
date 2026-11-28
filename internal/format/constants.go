// Port of constants.dart: the Cost constants. The Indent constants of that file
// are the older short style's; the tall style uses the Indent type of code_writer.go.
package format

const (
	CostArrow               = 0
	CostNormal              = 1
	CostAssign              = 1
	CostAssignBlock         = 2
	CostFirstBlockArgument  = 2
	CostPositionalArguments = 2
	CostSingleElementList   = 2
	CostSplitBlocks         = 2
	CostConstructorName     = 4
	CostIndex               = 4
	CostTypeArgument        = 4
	CostParameterType       = 4
)
