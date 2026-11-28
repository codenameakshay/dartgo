import 'package:meta/meta.dart';

enum E { a, b }

@immutable
class C {
  final E e;
  C(this.e) : assert(e == E.a);
}
