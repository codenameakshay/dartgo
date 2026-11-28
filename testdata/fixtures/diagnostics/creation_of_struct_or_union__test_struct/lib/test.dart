import 'dart:ffi';

final class A extends Struct {
  @Int32()
  external int a;
}

void f() {
  A();
}
