UnknownType? getValue() => null;
void f() {
  if (getValue() case final valueX!) {
    print(valueX);
  }
}
