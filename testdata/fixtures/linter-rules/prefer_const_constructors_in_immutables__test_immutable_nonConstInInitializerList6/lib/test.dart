import 'package:meta/meta.dart';
int notConst = 0;
@immutable
class C {
  final int f;
  C(Object f) : f = notConst;
}
