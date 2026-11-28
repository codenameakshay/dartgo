import 'package:meta/meta.dart';
class C {
  Object get n => m;
  // ignore: experimental_member_use
  void m(@mustBeConst int x) {}
}
