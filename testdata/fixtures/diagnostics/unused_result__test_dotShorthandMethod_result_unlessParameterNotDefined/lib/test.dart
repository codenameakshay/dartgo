import 'package:meta/meta.dart';

class A {
  @UseResult.unless(parameterDefined: 'fallback')
  static A make({A? fallback}) => fallback ?? A();
}

void f() {
  A value = .make();
  print(value);
}
