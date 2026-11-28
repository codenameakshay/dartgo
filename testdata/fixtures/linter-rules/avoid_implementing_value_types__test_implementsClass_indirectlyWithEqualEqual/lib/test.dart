class A {
  @override
  bool operator ==(Object o) => false;
}

class B extends A {}

class C implements B {}
