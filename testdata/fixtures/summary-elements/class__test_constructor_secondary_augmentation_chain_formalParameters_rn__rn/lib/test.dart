import 'dart:core' as core;
class A {
  A.named({core.int});
}
augment class A {
  augment A.named({core.int});
}
