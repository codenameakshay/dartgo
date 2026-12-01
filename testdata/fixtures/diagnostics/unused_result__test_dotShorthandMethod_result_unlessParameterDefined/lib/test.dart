import 'package:meta/meta.dart';

class A {
  @UseResult.unless(parameterDefined: 'fallback')
  static A make({A? fallback}) => fallback ?? A();
}

void f(A fallback) {
  A value = .make(fallback: fallback);
  print(value);
}
