import 'dart:js_interop';

extension type A(B _) {
  @JS()
  external A.bar();
}

extension type B(A _) {}
