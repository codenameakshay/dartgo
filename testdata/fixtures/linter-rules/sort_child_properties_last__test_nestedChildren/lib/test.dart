import 'package:flutter/widgets.dart';
void f() {
  Column(
    children: [
      Column(
        children: [
          Text('a'),
        ],
        key: Key(''),
      ),
      Text('b'),
      Text('c'),
      Text('d'),
    ],
    key: Key(''),
  );
}
