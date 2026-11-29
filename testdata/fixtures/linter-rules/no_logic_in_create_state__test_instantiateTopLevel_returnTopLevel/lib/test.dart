import 'package:flutter/widgets.dart';

class MyStatefulBad extends StatefulWidget {
  @override
  MyState createState() {
    global = MyState();
    return global;
  }
}

class MyState extends State<MyStatefulBad> {
  int field = 0;

  late BuildContext context;
  bool get mounted => false;
  Widget build(_) => MyStatefulBad();
}

var global = MyState();
