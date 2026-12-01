import 'dart:js_interop';

extension type Foo(JSObject _) {
  @JS()
  external factory Foo.bar();
}
