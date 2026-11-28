import 'dart:ffi';

final class C extends Struct {
  @Array.multi([8, 8])
  external Array<Array<Array<Uint8>>> a0;
}
