import 'dart:ffi';

final class A extends Union {
  @Int32()
  external int a;
}

void f() {
  A();
}
