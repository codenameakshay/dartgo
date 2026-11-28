import 'package:meta/meta.dart';
class A {
  @mustCallSuper
  static void set f(int value) {}
}
