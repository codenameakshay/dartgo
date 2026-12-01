import 'dart:ffi';

base mixin HeaderFields on Struct {
  @Int32()
  external int fieldA;
}

final class ExampleStruct implements HeaderFields {
  @override
  int fieldA = 0;
}
