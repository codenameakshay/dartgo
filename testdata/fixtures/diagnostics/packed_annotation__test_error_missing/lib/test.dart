import 'dart:ffi';

@Packed()
final class C extends Struct {
  external Pointer<Uint8> notEmpty;
}
