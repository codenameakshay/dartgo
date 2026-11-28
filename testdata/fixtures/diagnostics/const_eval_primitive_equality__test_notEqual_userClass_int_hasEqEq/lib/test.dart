class A {
  const A();
  bool operator ==(other) => false;
}

const a = A();
const b = a != 0;
