class C {
  dynamic f;

  C()
      : f = (C()..f = (C()..f = () => 42));
}
