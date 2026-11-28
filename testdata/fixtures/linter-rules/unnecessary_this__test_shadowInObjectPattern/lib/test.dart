class C {
  Object? value;
  bool equals(Object other) => switch (other) {
        C(:var value) => this.value == value,
        _ => false,
      };
}
