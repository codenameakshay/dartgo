import 'dart:ffi';

class Foo {
  @Native<IntPtr>()
  external int field;
}
