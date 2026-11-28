import 'dart:async';
void f(Stream stream) {
  E e = E(stream.listen((_) {}));
  e.cancel();
}
extension type E(StreamSubscription _s) implements StreamSubscription {}
