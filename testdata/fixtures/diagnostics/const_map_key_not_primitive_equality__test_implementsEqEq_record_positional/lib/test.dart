class A {
  const A();
  operator ==(other) => false;
}

const x = {
  (0, const A()): 0,
};
