class C {
  static C foo<T>() => throw 0;
}

C c = .foo<int, int>;
