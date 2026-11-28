// A stand-in for package:test with the matcher surface the ported analyzer tests use.
class Matcher {
  final String name;
  final Object? arg;
  const Matcher(this.name, [this.arg]);
}

class TypeMatcher<T> extends Matcher {
  const TypeMatcher() : super('isA');
  Matcher having(Object? Function(T) feature, String description, Object? matcher) => const Matcher('having');
}

const Matcher isTrue = Matcher('isTrue');
const Matcher isFalse = Matcher('isFalse');
const Matcher isNull = Matcher('isNull');
const Matcher isNotNull = Matcher('isNotNull');
const Matcher isEmpty = Matcher('isEmpty');
const Matcher isNotEmpty = Matcher('isNotEmpty');

Matcher equals(Object? expected) => Matcher('equals', expected);
Matcher hasLength(Object? matcher) => Matcher('hasLength', matcher);
Matcher same(Object? expected) => Matcher('same', expected);
Matcher unorderedEquals(Iterable<Object?> expected) => Matcher('unorderedEquals', expected);
Matcher isNot(Object? matcher) => Matcher('isNot', matcher);
Matcher throwsA(Object? matcher) => Matcher('throwsA', matcher);
Matcher contains(Object? expected) => Matcher('contains', expected);
TypeMatcher<T> isA<T>() => TypeMatcher<T>();

void expect(Object? actual, Object? matcher, {String? reason}) {}

Never fail(String message) => throw StateError(message);

const Matcher anything = Matcher('anything');
