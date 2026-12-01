// Code generated from SDK 3.14 lint diagnostics; DO NOT EDIT.
package lint

import "github.com/codenameakshay/dartgo/internal/diagnostic"

var codeFutureSyncValue = &diagnostic.Code{Name: "future_sync_value", UniqueName: "future_sync_value", Problem: "For synchronous values, `Future.syncValue` is more performant.", Correction: "Try replacing `Future.value` with `Future.syncValue`.", Type: diagnostic.TypeLint, NumParameters: 0, HasPublishedDocs: true}
var codeUnnecessaryThisAlias = &diagnostic.Code{Name: "unnecessary_this_alias", UniqueName: "unnecessary_this_alias", Problem: "Unnecessary 'this' alias.", Correction: "Try removing the variable and using 'this' directly.", Type: diagnostic.TypeLint, NumParameters: 0, HasPublishedDocs: false}
var codeUnawaitedFutureOr = &diagnostic.Code{Name: "unawaited_futures", UniqueName: "unawaited_future_or", Problem: "Missing an 'await' for the 'FutureOr' computed by this expression.", Correction: "Try adding an 'await'.", Type: diagnostic.TypeLint, NumParameters: 0, HasPublishedDocs: true}
var codeDiscardedFutureOr = &diagnostic.Code{Name: "discarded_futures", UniqueName: "discarded_future_or", Problem: "'FutureOr'-returning calls in a non-'async' function.", Correction: "Try making the enclosing function 'async' and awaiting the expression.", Type: diagnostic.TypeLint, NumParameters: 0, HasPublishedDocs: false}

var codeNoLeadingUnderscoresForLibraryPrefixesShadowed = &diagnostic.Code{Name: "no_leading_underscores_for_library_prefixes", UniqueName: "no_leading_underscores_for_library_prefixes_shadowed", Problem: "The library prefix '{0}' starts with an underscore.", Correction: "Try renaming the prefix to not start with an underscore.", Type: diagnostic.TypeLint, NumParameters: 1, HasPublishedDocs: true}
var codeNoLeadingUnderscoresForLocalIdentifiersShadowed = &diagnostic.Code{Name: "no_leading_underscores_for_local_identifiers", UniqueName: "no_leading_underscores_for_local_identifiers_shadowed", Problem: "The local variable '{0}' starts with an underscore.", Correction: "Try renaming the variable to not start with an underscore.", Type: diagnostic.TypeLint, NumParameters: 1, HasPublishedDocs: true}
