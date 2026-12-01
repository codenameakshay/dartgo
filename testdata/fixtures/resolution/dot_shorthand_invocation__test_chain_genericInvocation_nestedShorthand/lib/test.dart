class C {
  C();
  static C make<T>(T value) => C();
  C get self => this;
}

C value = .make<C>(.new()).self;
