        import 'dart:js_interop';

        @JS()
        @staticInterop
        class Foo {}

        void test<T extends Foo>() {
          try {
          } on T Function() catch (_) {
          } on Foo Function() catch (_) {
          } on T catch (_) {
          } on (T Function(),) catch (_) {
          }
        }
      