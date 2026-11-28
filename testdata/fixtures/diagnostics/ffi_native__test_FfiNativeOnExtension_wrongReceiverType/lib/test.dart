import 'dart:ffi';

extension on double {
  @Native<Bool Function(Int64, Int64)>(symbol: 'Dart_PostInteger')
  external bool postInteger(int message);
}

void f() {
  0.0.postInteger(0);
}
