        import 'dart:js_interop';

        extension type JSError(JSObject _) implements JSObject {}

        void test() {
          try {
          } on JSError catch (_) {
          }
        }
      