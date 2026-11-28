class A<T> {}

extension E on A {
  int get i => 1;
}

var x = A<int>.i;
