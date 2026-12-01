import 'package:meta/meta.dart';
var g = C()..m(1);
class C {
  // ignore: experimental_member_use
  void m(@mustBeConst int x) {}
}
