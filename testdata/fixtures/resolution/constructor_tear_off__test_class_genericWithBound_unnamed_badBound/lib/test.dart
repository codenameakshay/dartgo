class A<T extends num> {
  A();
}

void bar() {
  A<String>.new;
}
