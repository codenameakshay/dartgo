class C {
  static C? get nullable => null;
  C method() => this;
  C get self => this;
}

C? f() => .nullable?.method().self;
