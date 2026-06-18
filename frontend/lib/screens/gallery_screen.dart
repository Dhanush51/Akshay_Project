import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:frontend/services/api_client.dart';

class GalleryScreen extends ConsumerStatefulWidget {
  const GalleryScreen({super.key});

  @override
  ConsumerState<GalleryScreen> createState() => _GalleryScreenState();
}

class _GalleryScreenState extends ConsumerState<GalleryScreen> {
  bool _isLoading = true;
  String? _error;
  List<dynamic> _templates = [];

  @override
  void initState() {
    super.initState();
    _loadTemplates();
  }

  Future<void> _loadTemplates() async {
    final api = ref.read(apiClientProvider);
    if (!await api.hasToken()) {
      if (mounted) context.go('/login');
      return;
    }
    try {
      final res = await api.get('templates/');
      if (!mounted) return;
      setState(() {
        _templates = res.data ?? [];
        _error = null;
        _isLoading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error =
            "Unable to load templates. Please sign in again or check the backend.";
        _isLoading = false;
      });
    }
  }

  Future<void> _logout() async {
    await ref.read(apiClientProvider).clearSession();
    if (mounted) context.go('/login');
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text(
          'Question Paper Studio',
          style: TextStyle(fontWeight: FontWeight.bold),
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh),
            tooltip: 'Refresh templates',
            onPressed: _loadTemplates,
          ),
          IconButton(
            icon: const Icon(Icons.logout),
            tooltip: 'Sign out',
            onPressed: _logout,
          ),
          const SizedBox(width: 8),
        ],
      ),
      body: _isLoading
          ? const Center(child: CircularProgressIndicator())
          : Padding(
              padding: const EdgeInsets.all(24),
              child: LayoutBuilder(
                builder: (context, constraints) {
                  final isWide = constraints.maxWidth >= 980;
                  final gallery = _buildTemplateGallery(context);
                  if (!isWide) {
                    return gallery;
                  }
                  return Row(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Expanded(flex: 2, child: gallery),
                      const SizedBox(width: 24),
                      Expanded(child: _buildPreviewPanel(context)),
                    ],
                  );
                },
              ),
            ),
    );
  }

  Widget _buildTemplateGallery(BuildContext context) {
    final items = _templates.isEmpty ? _fallbackTemplates : _templates;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Start from a template',
          style: Theme.of(
            context,
          ).textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.w800),
        ),
        const SizedBox(height: 8),
        Text(
          'Pick a structure, then lock the subject, Bloom levels, marks, and source dataset.',
          style: Theme.of(context).textTheme.bodyMedium?.copyWith(
            color: Theme.of(context).colorScheme.onSurfaceVariant,
          ),
        ),
        if (_error != null) ...[
          const SizedBox(height: 16),
          MaterialBanner(
            content: Text(_error!),
            leading: const Icon(Icons.warning_amber),
            actions: [
              TextButton(onPressed: _loadTemplates, child: const Text('Retry')),
            ],
          ),
        ],
        const SizedBox(height: 24),
        Expanded(
          child: GridView.builder(
            gridDelegate: const SliverGridDelegateWithMaxCrossAxisExtent(
              maxCrossAxisExtent: 340,
              crossAxisSpacing: 16,
              mainAxisSpacing: 16,
              childAspectRatio: 1.28,
            ),
            itemCount: items.length,
            itemBuilder: (context, index) {
              final template = Map<String, dynamic>.from(items[index] as Map);
              return _TemplateCard(
                template: template,
                onTap: () => context.go('/generate'),
              );
            },
          ),
        ),
      ],
    );
  }

  Widget _buildPreviewPanel(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(24),
      decoration: BoxDecoration(
        color: Theme.of(context).colorScheme.surfaceContainerHighest,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            'Paper preview',
            style: Theme.of(
              context,
            ).textTheme.titleLarge?.copyWith(fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 20),
          Expanded(
            child: Container(
              padding: const EdgeInsets.all(24),
              decoration: BoxDecoration(
                color: Theme.of(context).colorScheme.surface,
                borderRadius: BorderRadius.circular(8),
                border: Border.all(
                  color: Theme.of(context).colorScheme.outlineVariant,
                ),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text(
                    'Institution Name',
                    textAlign: TextAlign.center,
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                  const SizedBox(height: 4),
                  const Text('Examination Name', textAlign: TextAlign.center),
                  const Divider(height: 32),
                  const Text(
                    'Section A: MCQ',
                    style: TextStyle(fontWeight: FontWeight.bold),
                  ),
                  const SizedBox(height: 8),
                  Text(
                    '1. ................................................',
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.onSurfaceVariant,
                    ),
                  ),
                  Text(
                    '2. ................................................',
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.onSurfaceVariant,
                    ),
                  ),
                  const SizedBox(height: 20),
                  const Text(
                    'Section B: Short Answer',
                    style: TextStyle(fontWeight: FontWeight.bold),
                  ),
                  const SizedBox(height: 8),
                  Text(
                    '3. ................................................',
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.onSurfaceVariant,
                    ),
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 16),
          SizedBox(
            height: 52,
            child: FilledButton.icon(
              onPressed: () => context.go('/generate'),
              icon: const Icon(Icons.description_outlined),
              label: const Text('Create Paper'),
            ),
          ),
        ],
      ),
    );
  }

  List<Map<String, dynamic>> get _fallbackTemplates => const [
    {
      "id": 0,
      "name": "Custom Paper",
      "description":
          "Create a new paper with your own marks, section format, and syllabus.",
      "allotted_time": 60,
      "total_marks": 20,
    },
  ];
}

class _TemplateCard extends StatelessWidget {
  const _TemplateCard({required this.template, required this.onTap});

  final Map<String, dynamic> template;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final marks = template['total_marks'] ?? 0;
    final time = template['allotted_time'] ?? 0;
    return Card(
      elevation: 1,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
      child: InkWell(
        borderRadius: BorderRadius.circular(8),
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.all(18),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Icon(
                    Icons.description_outlined,
                    color: Theme.of(context).colorScheme.primary,
                  ),
                  const Spacer(),
                  Chip(label: Text('$marks marks'), side: BorderSide.none),
                ],
              ),
              const Spacer(),
              Text(
                template['name']?.toString() ?? 'Untitled template',
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(
                  context,
                ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w800),
              ),
              const SizedBox(height: 8),
              Text(
                template['description']?.toString() ?? 'No description',
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.bodySmall?.copyWith(
                  color: Theme.of(context).colorScheme.onSurfaceVariant,
                ),
              ),
              const SizedBox(height: 12),
              Row(
                children: [
                  const Icon(Icons.timer_outlined, size: 16),
                  const SizedBox(width: 6),
                  Text('$time mins'),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
