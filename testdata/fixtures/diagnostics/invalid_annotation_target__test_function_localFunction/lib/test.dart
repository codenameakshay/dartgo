import 'package:meta/meta_meta.dart';

@Target({TargetKind.function})
class A {
  const A();
}

void f() {
  @A()
  // ignore: unused_element
  int g(int x) => 0;
}
