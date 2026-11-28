UnknownType getValue() => UnknownType();
void f() {
  if (getValue() case final valueX!) {
    print(valueX);
  }
}
