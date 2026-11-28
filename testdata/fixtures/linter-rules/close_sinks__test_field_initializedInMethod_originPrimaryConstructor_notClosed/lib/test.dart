import 'dart:io';
// ignore: unused_field_from_primary_constructor
class C(var IOSink _sink) {
  void init() {
    _sink = File('').openWrite();
  }
}
