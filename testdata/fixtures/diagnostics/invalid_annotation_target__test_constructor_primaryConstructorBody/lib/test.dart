import 'package:meta/meta_meta.dart';

@Target({TargetKind.constructor})
class A {
  const A();
}


class C(final int i) {
  @A()
  this;
}
