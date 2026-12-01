import 'dart:js_interop';

extension type Wrapper(JSObject _) {}

extension type Foo(Wrapper _) {
  @JS()
  external Foo.bar();
}
