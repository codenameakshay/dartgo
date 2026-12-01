import 'dart:js_interop';

extension type Foo(JSObject _) {
  @JS('Bar')
  external Foo.bar();
}
