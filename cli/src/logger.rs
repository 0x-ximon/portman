use tracing_appender::non_blocking::WorkerGuard;

#[derive(Debug)]
pub struct Logger {
    guard: WorkerGuard,
}

impl Logger {
    pub fn new() -> Self {
        let appender = tracing_appender::rolling::never("tmp", "dev.log");
        let (writer, guard) = tracing_appender::non_blocking(appender);

        tracing_subscriber::fmt()
            .with_writer(writer)
            .with_ansi(false)
            .json()
            .flatten_event(true)
            .init();

        Self { guard }
    }
}
