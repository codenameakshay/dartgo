import 'package:meta/meta.dart';
import '' as self;
/// Reference to [self.C.f].
var a = 1;
class C {
  // ignore: experimental_member_use
  void f(@mustBeConst int x) {}
}
