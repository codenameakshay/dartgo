import 'package:meta/meta.dart';

class C {
  // ignore: experimental_member_use
  void m(@mustBeConst int x) {}
}

extension on void Function(int) {
  void invoke(int value) => this(value);
}

void f(C c, int value) {
  c..m.invoke(value);
}
