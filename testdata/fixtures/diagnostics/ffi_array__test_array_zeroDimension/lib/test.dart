import 'dart:ffi';

final class MyStruct extends Struct {
  @Array(0)
  external Array<Int8> arr;
}
