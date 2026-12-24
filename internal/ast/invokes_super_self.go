package ast

// InvokesSuperSelf is MethodDeclarationExtension.invokesSuperSelf. It reports whether the method's body
// invokes the same-named member of super: a write for a setter, a read otherwise.
func InvokesSuperSelf(node *MethodDeclaration) bool {
	name, writing := node.Name().Lexeme(), node.IsSetter()
	isSuper := func(e Expression) bool { _, ok := e.(*SuperExpression); return ok }
	found := false
	Walk(node.Body(), func(n Node) bool {
		switch n := n.(type) {
		case *AssignmentExpression:
			if left, ok := n.LeftHandSide().(*PropertyAccess); writing && ok && isSuper(left.Target()) && left.PropertyName().Name() == name {
				found = true
				return false
			}
		case *BinaryExpression:
			if !writing && isSuper(n.LeftOperand()) && n.Operator().Lexeme() == name {
				found = true
				return false
			}
		case *MethodInvocation:
			if !writing && isSuper(n.Target()) && n.MethodName().Name() == name {
				found = true
				return false
			}
		case *PropertyAccess:
			if a, ok := n.Parent().(*AssignmentExpression); ok && a.LeftHandSide() == Expression(n) {
				break
			}
			if !writing && isSuper(n.Target()) && n.PropertyName().Name() == name {
				found = true
				return false
			}
		}
		return true
	})
	return found
}
