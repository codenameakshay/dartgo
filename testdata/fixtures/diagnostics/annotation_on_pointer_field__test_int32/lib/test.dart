import 'dart:ffi';
final class C extends Struct {
  @Int32()
  external Pointer<Float> x;
}
