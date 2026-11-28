import 'dart:io';
void f(IOSink sink) {
  E e = E(sink);
  e.close();
}
extension type E(IOSink _s) implements IOSink {}
