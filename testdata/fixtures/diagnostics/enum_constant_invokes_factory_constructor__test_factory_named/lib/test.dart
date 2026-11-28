enum E {
  e1,
  e2.named();

  const E();
  const factory E.named() = ET.named;
}

extension type const ET(E it) implements E {
  const ET.named() : this(E.e1);
}
