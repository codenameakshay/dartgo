import 'dart:io';
void f(IOSink sink) {
  E e = E(sink);
}
extension type E(IOSink _s) implements IOSink {}
