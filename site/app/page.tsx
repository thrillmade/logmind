import type { ReactNode } from "react";
import { CopyButton } from "./copy-button";

const REPO = "https://github.com/thrillmade/logmind";
const DOCS = `${REPO}/blob/main`;

const WHY =
  "Most of our support mail was about lost passwords. A link leaves nothing to lose.";

function Stop() {
  return <span className="text-accent">.</span>;
}

function Link({ href, children }: { href: string; children: ReactNode }) {
  return (
    <a href={href} className="link">
      {children}
    </a>
  );
}

function Prompt() {
  return (
    <span aria-hidden className="font-mono whitespace-pre select-none text-muted">
      ${" "}
    </span>
  );
}

// 1 command to copy, under the line that says when to use it.
function Command({
  id,
  when,
  name,
  children,
}: {
  id: string;
  when: string;
  name: string;
  children: ReactNode;
}) {
  return (
    <div className="grid grid-cols-[1fr_auto] items-center gap-x-6 gap-y-2 border-t border-rule py-5 first:border-0 first:pt-0">
      <p className="text-muted">{when}</p>
      <div className="sm:row-span-2">
        <CopyButton from={id} name={name} />
      </div>
      <p className="col-span-2 flex text-base text-foreground sm:col-span-1">
        <Prompt />
        <code id={id} className="wrap">
          {children}
        </code>
      </p>
    </div>
  );
}

// A section has its heading on the left and what it says on the right. With
// `rows`, its children take the full width below the heading.
function Section({
  id,
  title,
  rows = false,
  children,
}: {
  id?: string;
  title: string;
  rows?: boolean;
  children: ReactNode;
}) {
  return (
    <section
      id={id}
      className="border-t border-rule px-5 py-16 sm:px-10 sm:py-24 lg:px-16"
    >
      <div className="mx-auto grid max-w-7xl gap-x-12 gap-y-8 lg:grid-cols-12">
        <h2
          className={`display text-4xl leading-[1.1] text-balance sm:text-5xl sm:leading-[1.1] ${rows ? "lg:col-span-12" : "lg:col-span-4"}`}
        >
          {title}
          <Stop />
        </h2>
        <div className={rows ? "lg:col-span-12" : "lg:col-span-8"}>
          {children}
        </div>
      </div>
    </section>
  );
}

function Verb({
  name,
  children,
  shown,
}: {
  name: string;
  children: ReactNode;
  shown: ReactNode;
}) {
  return (
    <div className="grid gap-x-12 gap-y-6 border-t border-rule py-10 last:pb-0 lg:grid-cols-12">
      <div className="lg:col-span-4">
        <h3 className="font-mono text-xl leading-7 text-foreground">{name}</h3>
        <p className="mt-3 max-w-[56ch]">{children}</p>
      </div>
      <pre className="wrap text-sm leading-6 sm:text-base sm:leading-7 lg:col-span-8">
        {shown}
      </pre>
    </div>
  );
}

export default function Home() {
  return (
    <>
      <header className="px-5 py-6 sm:px-10 lg:px-16">
        <div className="mx-auto flex max-w-7xl items-center justify-between">
          <p className="display text-2xl">
            logmind
            <Stop />
          </p>
          <Link href={REPO}>GitHub</Link>
        </div>
      </header>

      <main className="text-lg leading-7">
        <div className="px-5 pt-12 pb-16 sm:px-10 sm:pt-16 sm:pb-24 lg:px-16">
          <div className="mx-auto max-w-7xl">
            <h1 className="display headline">
              Write down <em>why</em>
              <Stop />
            </h1>
            <div className="mt-12 grid gap-x-12 gap-y-12 lg:grid-cols-2">
              <div>
                <p className="display text-2xl leading-8 tracking-normal sm:text-3xl sm:leading-10">
                  logmind is a small{" "}
                  <span className="whitespace-nowrap">command-line</span> tool
                  that keeps the reasons behind a project’s changes.
                </p>
                <p className="mt-5 max-w-[56ch]">
                  Each reason goes into a file in your git repository, next to
                  the work. Later, a person or an AI agent can read why
                  something is the way it is before they change it.
                </p>
              </div>
              <div>
                <Command
                  id="brew"
                  when="On a Mac, with Homebrew"
                  name="the Homebrew command"
                >
                  brew install thrillmade/tap/logmind
                </Command>
                <p className="-mt-2 pb-5 text-base leading-6 text-muted">
                  If you already have 1.x, upgrade before you go on:{" "}
                  <code>brew upgrade thrillmade/tap/logmind</code>. Check that{" "}
                  <code className="whitespace-nowrap">logmind --version</code>{" "}
                  prints 2 or higher.
                </p>
                <Command
                  id="init"
                  when="Then, in your project’s git repository"
                  name="the init command"
                >
                  logmind init
                </Command>
                <p className="border-t border-rule pt-5">
                  <Link href="#install">Other ways to install</Link>
                </p>
              </div>
            </div>
          </div>
        </div>

        <Section title="The 3 commands" rows>
          <Verb
            name="logmind log"
            shown={
              <>
                <Prompt />
                {`logmind log "Sign people in with an email link, not a password" \\\n  -r "`}
                <mark>{WHY}</mark>
                {`" \\\n  -a "Keep passwords, and make the reset page easier" \\\n  -i "When our email is down, nobody can sign in"`}
              </>
            }
          >
            Adds a reason to the file for the branch you’re on. <code className="whitespace-nowrap">-a</code>{" "}
            adds another way you considered, and <code className="whitespace-nowrap">-i</code> adds something
            that follows from the choice. Both are optional.
          </Verb>
          <Verb
            name="logmind timeline"
            shown={
              <>
                <Prompt />
                {`logmind timeline\n## 2026-12-31 02:57 - Sign people in with an email link, not a password\ndocs/decisions-branches/feat__sign-in.md\n\n**Reasoning:** `}
                <mark>{WHY}</mark>
                {`\n\n**Alternatives considered:** Keep passwords, and make the reset page easier\n\n**Implications:**\n- When our email is down, nobody can sign in\n\n---`}
              </>
            }
          >
            Prints the project’s newest 10 reasons, newest first.{" "}
            <code className="whitespace-nowrap">--all</code> prints them all.
          </Verb>
          <Verb
            name="logmind init"
            shown={
              <>
                <Prompt />
                {`logmind init\nMade AGENTS.md with the logmind block in it.`}
              </>
            }
          >
            Puts a short block of instructions in <code>AGENTS.md</code>.
          </Verb>
        </Section>

        <Section title="How agents pick it up">
          <p className="display text-2xl leading-8 tracking-normal sm:text-3xl sm:leading-10">
            Many AI agents read <code>AGENTS.md</code> when they start work in a
            project. The block{" "}
            <code className="whitespace-nowrap">logmind init</code> puts there tells them
            to <em>read the reasons</em> before they change how
            something works, and to <em>write one</em> when they choose.
          </p>
          <p className="mt-5">
            Commit <code>AGENTS.md</code> so that everyone’s agents get it.
          </p>
        </Section>

        <Section title="What it never does">
          <ul className="display text-2xl leading-8 tracking-normal sm:text-3xl sm:leading-10">
            {[
              <>
                It <em>never</em> commits or pushes. You do that.
              </>,
              <>
                It <em>never</em> stops a commit or a merge.
              </>,
              <>
                It <em>never</em> uses the network.
              </>,
              <>
                It <em>never</em> changes what you wrote in{" "}
                <code>AGENTS.md</code> outside its own block.
              </>,
            ].map((line, i) => (
              <li
                key={i}
                className="border-t border-rule py-5 first:border-0 first:pt-0 last:pb-0"
              >
                {line}
              </li>
            ))}
          </ul>
        </Section>

        <Section id="install" title="Other ways to install">
          <Command
            id="curl"
            when="On a Mac or Linux, without Homebrew"
            name="the install script command"
          >
            curl -fsSL https://logmind.dev/
            <wbr />
            install.sh | bash
          </Command>
          <Command id="go" when="With Go" name="the Go command">
            go install github.com/thrillmade/
            <wbr />
            logmind/v2/
            <wbr />
            cmd/logmind@latest
          </Command>
          <p className="border-t border-rule py-5">
            For Windows, download it from the{" "}
            <Link href={`${REPO}/releases`}>releases page</Link>.
          </p>
          <p className="border-t border-rule pt-5">
            Coming from 1.x? Upgrade first. logmind reads the entries you already
            have.{" "}
            <Link href={`${DOCS}/docs/design.md#moving-an-old-project-over`}>
              Moving an old project over
            </Link>{" "}
            has the steps to take out the hooks, workflows, and pages 1.x left.
          </p>
        </Section>
      </main>

      <footer className="border-t border-rule px-5 py-10 sm:px-10 lg:px-16">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center gap-x-8 gap-y-4">
          <Link href={`${DOCS}/docs/decision-format.md`}>
            Writing a decision
          </Link>
          <Link href={`${DOCS}/docs/design.md`}>The design</Link>
          <Link href={`${DOCS}/CONTRIBUTING.md`}>Contributing</Link>
          <Link href={`${DOCS}/LICENSE`}>MIT license</Link>
          <a href="https://thrillmot.com" className="w-full py-2 sm:ml-auto sm:w-auto">
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src="/thrllmt.svg"
              alt="thrllmt"
              width={87}
              height={20}
              className="logo h-4 w-auto"
            />
          </a>
        </div>
      </footer>
    </>
  );
}
