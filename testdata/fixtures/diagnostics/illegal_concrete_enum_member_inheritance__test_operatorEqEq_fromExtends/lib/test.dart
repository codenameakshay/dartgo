class A {
  bool operator ==(Object other) => false;
}

abstract class B extends A implements Enum {}
