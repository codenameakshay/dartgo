import 'dart:async';
void f(Stream stream) {
  E e = E(stream.listen((_) {}));
}
extension type E(StreamSubscription _s) implements StreamSubscription {}
