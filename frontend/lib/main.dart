import 'package:flutter/material.dart';
import 'pages/login.dart';

void main() {
  runApp(const LiftyApp());
}

class LiftyApp extends StatelessWidget {
  const LiftyApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Lifty',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(
          seedColor: Colors.blue,
        ),
        useMaterial3: true,
      ),
      home: const LoginPage(),
    );
  }
}
