class A {
  num get x => 0;
  set x(num value) {}
}
class B {
  num? get x => 0;
  set x(num value) {}
}

void f(A? a, B? b) {
  (a)?.x = 1;
  (a)?.x += 2;
  (b)?.x ??= 3;
}
