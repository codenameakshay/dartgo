import 'package:meta/meta.dart';

const x = bool.fromEnvironment('dart.library.js_util');

@immutable
class A {
  const A(List<int> p);
}

var a = A([
  if (x) e(),
]);

int e() => 7;
