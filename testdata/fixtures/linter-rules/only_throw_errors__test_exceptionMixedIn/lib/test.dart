// @dart=2.19
class Err extends Object with Exception {}

void f() {
  throw Err();
}
