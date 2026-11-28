import 'package:meta/meta.dart';
@doNotStore
class A {
  String get v => '';
}

String f = A().v;
