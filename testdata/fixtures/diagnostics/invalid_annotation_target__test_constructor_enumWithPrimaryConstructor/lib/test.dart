import 'package:meta/meta_meta.dart';

@Target({TargetKind.constructor})
class A {
  const A();
}

@A()
enum C(int i) {
  a(1), b(2), c(3);
}
