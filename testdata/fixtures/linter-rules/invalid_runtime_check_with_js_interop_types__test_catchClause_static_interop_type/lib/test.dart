        import 'dart:js_interop';

        @JS()
        @staticInterop
        class Foo {}

        void test() {
          try {
          } on Foo catch (_) {
          }
        }
      