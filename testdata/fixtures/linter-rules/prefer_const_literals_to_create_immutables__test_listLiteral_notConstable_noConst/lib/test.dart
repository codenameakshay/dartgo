import 'package:meta/meta.dart';
@immutable
class C {
  const C(List<Object> p);
}
class D {}
var x = C([D()]);
