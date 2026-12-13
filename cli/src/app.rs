use std::{io, panic};

use anyhow::Result;
use crossterm::event::{KeyCode, MouseButton, MouseEventKind};
use ratatui::{
    backend::CrosstermBackend,
    crossterm::{
        event::{DisableMouseCapture, EnableMouseCapture},
        execute,
        terminal::{self, EnterAlternateScreen, LeaveAlternateScreen},
    },
    layout::Position,
};
use tracing::{error, info};

use crate::{
    events::{Event, Events},
    logger::Logger,
    meta::Action,
    model::Model,
    services::auth_service::AuthService,
    state::State,
};

pub type Terminal = ratatui::Terminal<CrosstermBackend<io::Stdout>>;

#[derive(Debug)]
pub struct App {
    model: Model,
    state: State,
    events: Events,
    logger: Logger,
    terminal: Terminal,
}

impl App {
    pub fn new(terminal: Terminal, events: Events, logger: Logger) -> Self {
        let model = Model::new();
        let state = State::new();

        Self {
            model,
            state,
            events,
            logger,
            terminal,
        }
    }

    pub fn init(&mut self) -> Result<()> {
        terminal::enable_raw_mode()?;
        execute!(io::stdout(), EnterAlternateScreen, EnableMouseCapture)?;

        let panic_hook = panic::take_hook();
        panic::set_hook(Box::new(move |panic| {
            Self::reset().expect("failed to reset the terminal");
            panic_hook(panic);
        }));

        self.terminal.hide_cursor()?;
        self.terminal.clear()?;

        Ok(())
    }

    pub fn deinit(&mut self) -> Result<()> {
        Self::reset()?;
        self.terminal.show_cursor()?;
        Ok(())
    }

    pub fn run(&mut self) -> Result<()> {
        loop {
            self.terminal.draw(|frame| {
                frame.render_stateful_widget(&self.model, frame.area(), &mut self.state)
            })?;

            match self.events.next()? {
                Event::Tick => {}
                Event::Key(k) => match k.code {
                    KeyCode::Esc => return Ok(()),
                    _ => {}
                },
                Event::Mouse(m) => {
                    let position = Position::new(m.column, m.row);
                    match m.kind {
                        MouseEventKind::Down(MouseButton::Left) => {
                            if let Some(action) = self.state.hit(position) {
                                self.execute(action);
                            }
                        }
                        MouseEventKind::Moved => self.state.hovered = self.state.hit(position),
                        _ => {}
                    }
                }

                Event::Resize(w, h) => {
                    _ = (w, h);
                }

                Event::Quit => return Ok(()),
            }
        }
    }

    fn execute(&self, action: Action) {
        match action {
            Action::Authenticate => {
                let service = AuthService::new();
                match service.authenticate() {
                    Ok(user) => {
                        info!(user = ?user);
                    }
                    Err(ref err) => {
                        error!(error = ?err);
                    }
                }
            }
            Action::Register => {}
        }
    }

    fn reset() -> Result<()> {
        terminal::disable_raw_mode()?;
        execute!(io::stdout(), LeaveAlternateScreen, DisableMouseCapture)?;
        Ok(())
    }
}
