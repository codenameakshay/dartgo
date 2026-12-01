class TestFailure implements Exception {
  final String message;
  TestFailure(this.message);
  @override
  String toString() => message;
}

class Matcher {
  final bool Function(Object?) test;
  final String description;
  const Matcher(this.test, this.description);
}

final isNull = Matcher((v) => v == null, 'null');
final isNotNull = Matcher((v) => v != null, 'not null');
final isTrue = Matcher((v) => v == true, 'true');
final isFalse = Matcher((v) => v == false, 'false');
final isPositive = Matcher((v) => v is num && v > 0, 'positive');
final isEmpty = Matcher((v) => (v as dynamic).isEmpty as bool, 'empty');
final isNotEmpty = Matcher((v) => (v as dynamic).isNotEmpty as bool, 'not empty');
Matcher same(Object? expected) =>
    Matcher((v) => identical(v, expected), 'same instance');
Matcher hasLength(int n) =>
    Matcher((v) => (v as dynamic).length == n, 'length $n');

void expect(Object? actual, Object? matcher, {String? reason}) {
  var ok = matcher is Matcher ? matcher.test(actual) : actual == matcher;
  if (!ok) {
    var want = matcher is Matcher ? matcher.description : '$matcher';
    throw TestFailure('expected $want, got $actual${reason == null ? '' : ': $reason'}');
  }
}

Matcher isA<T>() => Matcher((v) => v is T, 'isA<$T>');

Never fail(String message) => throw TestFailure(message);

Matcher contains(Object? element) => Matcher(
  (v) => (v as Iterable).contains(element),
  'contains $element',
);
