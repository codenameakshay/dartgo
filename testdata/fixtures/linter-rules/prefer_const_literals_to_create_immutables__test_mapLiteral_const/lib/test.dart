import 'package:meta/meta.dart';
@immutable
class C {
  const C(Map<int, int> p);
}
var x = C(const {1: 2});
