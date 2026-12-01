import 'dart:js_interop' as js;

extension type Foo(js.JSObject _) {
  @js.JS()
  external Foo.bar();
}
