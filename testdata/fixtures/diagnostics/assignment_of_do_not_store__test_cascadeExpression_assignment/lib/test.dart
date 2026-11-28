import 'package:meta/meta.dart';

final f = A()..f = v;

class A {
  String f = '';
}

@doNotStore
String get v => '';
