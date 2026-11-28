import 'package:meta/meta.dart';

final f = A()..v;

class A {
  @doNotStore
  String get v => '';
}
