import 'dart:io';
void f() {
  IOSink sink = File('').openWrite();
  sink.close();
}
