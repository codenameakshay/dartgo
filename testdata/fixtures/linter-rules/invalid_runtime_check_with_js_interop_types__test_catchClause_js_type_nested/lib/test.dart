        import 'dart:js_interop';

        void test<T extends JSNumber>() {
          try {
          } on List<JSString> catch (_) {
          } on T catch (_) {
          } on List<T> catch (_) {
          } on (List<T>,) catch (_) {
          }
        }
      