import '' as self;

void f() {
  (switch (self.toString()) {
    'int' => null,
    _ => null,
  });
}

String toString() => '';
