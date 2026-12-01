import 'package:meta/meta.dart';
class A<T> {
  @literal
  const A.named();
}
typedef Alias = A<int>;
var a = Alias.named();
