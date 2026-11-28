class A {
  A({required int a, required double b});
}

class B({String o1, super.a, String o2, super.b}) extends A;
