import 'dart:io';
class C(var IOSink _sink) {
  void init() {
    _sink = File('').openWrite();
  }

  void dispose() {
    _sink.close();
  }
}
