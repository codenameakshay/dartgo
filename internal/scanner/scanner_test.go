package scanner

import "testing"

func TestScanDirectivesStopsAfterImportAndReportsLanguageVersion(t *testing.T) {
	input := []byte("#!/usr/bin/env dart\n// @dart=3.4\nimport \"pkg.dart\";\nvoid main() {}")
	var callbackCount int
	var callbackScanner *Utf8BytesScanner
	var callbackVersion *Token
	result := ScanDirectives(input, &ScannerConfiguration{
		EnableTripleShift: true,
	}, func(scanner *Utf8BytesScanner, version *Token) {
		callbackCount++
		callbackScanner = scanner
		callbackVersion = version
	})

	if callbackCount != 1 || callbackScanner == nil || callbackVersion == nil {
		t.Fatalf("language-version callback = (%d, %p, %p), want one call with scanner and token", callbackCount, callbackScanner, callbackVersion)
	}
	if callbackVersion.Major() != 3 || callbackVersion.Minor() != 4 {
		t.Fatalf("language version = %d.%d, want 3.4", callbackVersion.Major(), callbackVersion.Minor())
	}

	wantTypes := []*TokenType{TokenTypeScriptTag, KeywordImport, TokenTypeString, TokenTypeSemicolon, TokenTypeEof}
	token := result.Tokens
	for i, want := range wantTypes {
		if token == nil {
			t.Fatalf("directive token %d is missing; want %s", i, want.Name)
		}
		if token.Type != want {
			t.Fatalf("directive token %d = %s, want %s", i, token.Type.Name, want.Name)
		}
		if token == callbackVersion {
			t.Fatal("language-version header unexpectedly appears in the directive token stream")
		}
		if token.IsA(TokenTypeEof) && token.Next != token {
			t.Fatal("EOF token does not point to itself")
		}
		token = token.Next
	}
	if token == nil || !token.IsA(TokenTypeEof) || token.Next != token {
		t.Fatal("directive scan did not stop at its single EOF token")
	}
}

func TestScanRecoveryKeepsGroupAndTokenLinks(t *testing.T) {
	result := Scan([]byte("/* head */ {[1}"), &ScannerConfiguration{EnableTripleShift: true}, true, nil, false)
	var tokens []*Token
	for token := result.Tokens; token != nil; token = token.Next {
		tokens = append(tokens, token)
		if token.IsA(TokenTypeEof) {
			break
		}
	}

	if len(tokens) != 7 {
		t.Fatalf("recovered token count = %d, want 7", len(tokens))
	}
	if !tokens[0].IsErrorToken() {
		t.Fatalf("first recovered token = %s, want unmatched-group error", tokens[0].Type.Name)
	}
	wantTypes := []*TokenType{
		TokenTypeBadInput,
		TokenTypeOpenCurlyBracket,
		TokenTypeOpenSquareBracket,
		TokenTypeInt,
		TokenTypeCloseSquareBracket,
		TokenTypeCloseCurlyBracket,
		TokenTypeEof,
	}
	for i, want := range wantTypes {
		if tokens[i].Type != want {
			t.Fatalf("recovered token %d = %s, want %s", i, tokens[i].Type.Name, want.Name)
		}
	}
	openCurly, openSquare := tokens[1], tokens[2]
	integer, syntheticClose := tokens[3], tokens[4]
	closeCurly, eof := tokens[5], tokens[6]
	if !syntheticClose.IsSynthetic() {
		t.Fatal("inserted square closer is not synthetic")
	}
	if openSquare.EndGroup() != syntheticClose {
		t.Fatalf("square endGroup = %p, want synthetic closer %p", openSquare.EndGroup(), syntheticClose)
	}
	if openCurly.EndGroup() != closeCurly {
		t.Fatalf("curly endGroup = %p, want real closer %p", openCurly.EndGroup(), closeCurly)
	}
	comment := openCurly.PrecedingComments()
	if comment == nil || comment.Lexeme() != "/* head */" || comment.CommentParent() != openCurly {
		t.Fatal("leading comment is not attached to the open curly group")
	}
	if syntheticClose.BeforeSynthetic() != integer {
		t.Fatalf("synthetic closer beforeSynthetic = %p, want integer token %p", syntheticClose.BeforeSynthetic(), integer)
	}
	if integer.Next != syntheticClose || syntheticClose.Previous != integer || syntheticClose.Next != closeCurly || closeCurly.Previous != syntheticClose {
		t.Fatal("recovered group token links are inconsistent around the synthetic closer")
	}
	if closeCurly.Next != eof || eof.Previous != closeCurly || eof.Next != eof {
		t.Fatal("recovered token links are inconsistent at EOF")
	}
}
