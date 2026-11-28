class A {}

class B() extends A {
  B.foo() : this();
  B.bar() : this();
  this : this.foo(), this.bar();
}
