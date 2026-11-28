import 'package:meta/meta.dart';

enum E { a, b }

@immutable
class C {
  final bool isA;
  C(E e) : isA = e == E.a;
}
