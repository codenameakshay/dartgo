// Declarations of the package:test API the flow analysis tests use, so the
// translator can resolve them. The Go side is in internal/flow/testlib_test.go.
class Matcher {}

void test(String description, dynamic Function() body) {}
void group(String description, void Function() body) {}
void setUp(dynamic Function() body) {}
void tearDown(dynamic Function() body) {}
void expect(dynamic actual, dynamic matcher, {String? reason}) {}
Never fail(String message) => throw message;

Matcher equals(Object? expected) => Matcher();
Matcher same(Object? expected) => Matcher();
Matcher isNot(Object? matcher) => Matcher();
Matcher unorderedEquals(Iterable<Object?> expected) => Matcher();
Matcher contains(Object? expected) => Matcher();
Matcher predicate(bool Function(dynamic) f, [String description = '']) => Matcher();
Matcher throwsA(Object? matcher) => Matcher();
Matcher startsWith(String prefix) => Matcher();
Matcher isA<T>() => Matcher();
final Matcher isEmpty = Matcher();
final Matcher isNotEmpty = Matcher();
final Matcher isNull = Matcher();
final Matcher isNotNull = Matcher();
final Matcher isTrue = Matcher();
final Matcher isFalse = Matcher();
