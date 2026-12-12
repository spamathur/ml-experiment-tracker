INSERT INTO projects (name, description)
VALUES
(
    'BERT Sentiment Analysis',
    'Compare BERT configurations for sentiment classification'
),
(
    'CIFAR-10 Classification',
    'Compare image classification models on CIFAR-10'
),
(
    'MNIST Classification',
    'Compare neural network configurations on MNIST'
);


INSERT INTO models (name, version, framework)
VALUES
('BERT Base', 'v1', 'PyTorch'),
('DistilBERT', 'v1', 'PyTorch'),
('ResNet50', 'v1', 'PyTorch'),
('Simple CNN', 'v1', 'PyTorch');


INSERT INTO datasets (name, version, description)
VALUES
(
    'IMDB Reviews',
    'v1',
    'Movie review sentiment classification dataset'
),
(
    'CIFAR-10',
    'v1',
    'Image classification dataset'
),
(
    'MNIST',
    'v1',
    'Handwritten digit classification dataset'
);


INSERT INTO experiments (
    project_id,
    model_id,
    dataset_id,
    name,
    learning_rate,
    batch_size,
    epochs,
    accuracy,
    training_time_minutes,
    status,
    experiment_date
)
VALUES
(
    1,
    1,
    1,
    'BERT Run 1',
    0.0000200000,
    32,
    5,
    0.9170,
    43.5,
    'completed',
    '2026-10-20 14:00:00'
),
(
    1,
    2,
    1,
    'DistilBERT Run 1',
    0.0000300000,
    16,
    4,
    0.9030,
    31.2,
    'completed',
    '2026-10-22 15:30:00'
),
(
    2,
    3,
    2,
    'ResNet50 Run 1',
    0.0010000000,
    64,
    20,
    0.9410,
    87.4,
    'completed',
    '2026-10-25 12:00:00'
);