import 'dart:ffi';

final class MyStruct extends Struct {
  @Array.multi([0, 2])
  external Array<Array<Int8>> arr;
}
