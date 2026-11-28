// @dart = 3.4
// (pre wildcard-variables)

import 'package:meta/meta.dart';

class A {
  @useResult
  int foo() => 0;
}

void main() {
  var _ = A().foo();
}
