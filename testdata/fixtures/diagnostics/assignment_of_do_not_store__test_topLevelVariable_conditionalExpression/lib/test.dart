import 'package:meta/meta.dart';

class A {
  final f = 1 == 2 ? v : v;
}

@doNotStore
String get v => '';
