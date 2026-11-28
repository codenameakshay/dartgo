class A {
  @override
  bool operator ==(Object other) => false;
}

class B extends A {
  bool operator ==(Object other) => true;
}
