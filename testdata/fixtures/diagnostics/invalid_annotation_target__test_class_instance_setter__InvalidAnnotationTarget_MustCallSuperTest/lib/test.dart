import 'package:meta/meta.dart';

class A {
  @mustCallSuper
  void set s(int value) {}
}
