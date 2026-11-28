import 'package:meta/meta.dart';

class A {
  @mustBeOverridden
  int f = 0;
}

class B(var int f) extends A;
