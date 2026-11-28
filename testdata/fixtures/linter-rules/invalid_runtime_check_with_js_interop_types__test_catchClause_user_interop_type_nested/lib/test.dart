        import 'dart:js_interop';

        extension type JSError(JSObject _) implements JSObject {}

        void test<T extends JSError>() {
          try {
          } on Map<String, T> catch (_) {
          } on Map<String, JSError> catch (_) {
          } on T catch (_) {
          } on (Map<String, T>,) catch (_) {
          }
        }
      