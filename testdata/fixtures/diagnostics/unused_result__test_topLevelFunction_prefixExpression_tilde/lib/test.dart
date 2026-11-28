import 'package:meta/meta.dart';

@useResult
int foo() => 1;

int f() {
  return ~foo();
}
