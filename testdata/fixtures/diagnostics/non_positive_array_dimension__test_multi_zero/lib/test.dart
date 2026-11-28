import "dart:ffi";

final class MyStruct extends Struct {
  @Array.multi([0])
  external Array<Uint8> a0;
}
