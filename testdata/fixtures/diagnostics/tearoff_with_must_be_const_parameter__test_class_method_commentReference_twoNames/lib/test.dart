import 'package:meta/meta.dart';
/// Reference to [C.f].
var a = 1;
class C {
  // ignore: experimental_member_use
  void f(@mustBeConst int x) {}
}
