#![allow(dead_code)]

use std::io;

use anyhow::Result;
use app::App;
use ratatui::{backend::CrosstermBackend, Terminal};

use crate::{events::Events, logger::Logger};

mod app;
mod configs;
mod events;
mod logger;
mod meta;
mod model;
mod screens;
mod services;
mod state;
mod widgets;

fn main() -> Result<()> {
    let backend = CrosstermBackend::new(io::stdout());
    let terminal = Terminal::new(backend)?;
    let events = Events::new(250);
    let logger = Logger::new();

    let mut app = App::new(terminal, events, logger);
    app.init()?;
    app.run()?;
    app.deinit()?;

    Ok(())
}
