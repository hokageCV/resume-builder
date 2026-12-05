export type Experience = {
  company: string
  companyURL: string
  stack: string
  title: string
  dates: string
  bullets: string[]
}

export type Project = {
  name: string
  url: string
  liveURL: string
  description: string[]
}

export type Education = {
  school: string
  degree: string
  location: string
  dates: string
}

export type ResumeData = {
  name: string
  email: string
  phone: string
  location: string
  website: string
  linkedin: string
  github: string
  summary: string
  experience: Experience[]
  projects: Project[]
  skills: string
  education: Education[]
}

export function escapeLatex(text: string): string {
  return text.replace(/[&%$#_{}~^\\]/g, (char) => {
    const escaped: Record<string, string> = {
      '&': String.raw`\&`, '%': String.raw`\%`, '$': String.raw`\$`,
      '#': String.raw`\#`, '_': String.raw`\_`, '{': String.raw`\{`,
      '}': String.raw`\}`, '~': String.raw`\textasciitilde{}`,
      '^': String.raw`\textasciicircum{}`, '\\': String.raw`\textbackslash{}`,
    }
    return escaped[char]
  })
}

function line(value: string): string {
  return escapeLatex(value.trim()).replace(/[\r\n]+/g, ' ')
}

export function resumeToLatex(data: ResumeData): string {
  const sections: string[] = [
    String.raw`\documentclass[letterpaper,11pt]{article}
\usepackage[empty]{fullpage}
\usepackage{titlesec}
\usepackage{needspace}
\usepackage{enumitem}
\usepackage[hidelinks]{hyperref}
\usepackage{ifthen}
\usepackage{tabularx}
\usepackage[T1]{fontenc}
\usepackage{lmodern}
\usepackage{xcolor}
\definecolor{softblue}{RGB}{70,130,180}
\definecolor{mainHeading}{HTML}{f3622b}
\titleformat{\section}{\vspace{-4pt}\scshape\raggedright\large}{}{0em}{}[\color{black}\titlerule\vspace{-5pt}]
\titlespacing*{\section}{0pt}{-4pt}{-5pt}
\newcommand{\resumeSection}[1]{\Needspace{4\baselineskip}\section{{\textcolor{mainHeading}{#1}}}}
\setlength{\parindent}{0pt}
\setlength{\parskip}{0pt}
\setlength{\tabcolsep}{0pt}
\newcommand{\resumeItem}[1]{\item\small{#1 \vspace{-6pt}}}
\newcommand{\resumeItemListStart}{\begin{itemize}}
\newcommand{\resumeItemListEnd}{\end{itemize}\vspace{-9pt}}
\newcommand{\resumeSubHeadingListStart}{\begin{itemize}[leftmargin=0.15in,label={}]}
\newcommand{\resumeSubHeadingListEnd}{\end{itemize}}
\newcommand{\resumeSubheadingConditional}[4]{\vspace{-2pt}\item\ifthenelse{\equal{#1}{} \AND \equal{#2}{}}{}{\begin{tabular*}{0.97\textwidth}[t]{p{0.68\textwidth}@{\extracolsep{\fill}}r}\ifthenelse{\equal{#1}{}}{}{\textbf{#1}} & \ifthenelse{\equal{#2}{}}{}{#2}\\\end{tabular*}}\ifthenelse{\equal{#3}{} \AND \equal{#4}{}}{}{\begin{tabular*}{0.97\textwidth}[t]{p{0.68\textwidth}@{\extracolsep{\fill}}r}\textit{\small #3} & {\small #4}\\\end{tabular*}}\vspace{-7pt}}
\newcommand{\resumeSubheadingTitleDate}[2]{\vspace{-2pt}\item\begin{tabular*}{0.97\textwidth}[t]{p{0.68\textwidth}@{\extracolsep{\fill}}r}\textit{\small #1} & {\small #2}\\\end{tabular*}\vspace{-7pt}}
\newcommand{\resumeProjectHeading}[2]{\item\begin{tabular*}{0.97\textwidth}{l@{\extracolsep{\fill}}r}#1 & #2\\\end{tabular*}\vspace{-7pt}}
\newcommand{\resumeSubheading}[4]{\vspace{-2pt}\item\begin{tabular*}{0.97\textwidth}[t]{p{0.68\textwidth}@{\extracolsep{\fill}}r}\textbf{#1} & #2\\\textit{\small#3} & \textit{\small #4}\\\end{tabular*}\vspace{-7pt}}
\newcommand{\resumeCompanyHeading}[2]{\vspace{-2pt}\item\textbf{#1}\\[1pt]{\footnotesize #2}\vspace{3pt}}
\renewcommand\labelitemii{{\small\textbullet}}
\pagenumbering{gobble}
\raggedbottom
\raggedright
\begin{document}`,
  ]

  const contact: string[] = []
  if (data.email) contact.push(String.raw`\href{mailto:${line(data.email)}}{${line(data.email)}}`)
  if (data.phone) contact.push(line(data.phone))
  if (data.location) contact.push(line(data.location))
  const links: string[] = []
  if (data.website) links.push(String.raw`\href{${safeURL(data.website)}}{${line(data.website)}}`)
  if (data.linkedin) links.push(String.raw`\href{${safeURL(data.linkedin)}}{${line(data.linkedin)}}`)
  if (data.github) links.push(String.raw`\href{${safeURL(data.github)}}{${line(data.github)}}`)

  const contactIcon = [
    data.email && String.raw`\href{mailto:${line(data.email)}}{${line(data.email)}}`,
    data.phone && line(data.phone),
    data.location && line(data.location),
  ].filter(Boolean).join(String.raw`\quad `)
  const leftHeader = [
    String.raw`\textbf{\Huge ${line(data.name) || 'Your Name'}} \\[6pt]`,
    String.raw`\small`,
    contactIcon,
  ].filter(Boolean).join('\n')
  const rightHeader = [
    data.website && String.raw`\href{${safeURL(data.website)}}{${line(data.website)}}`,
    data.linkedin && String.raw`\href{${safeURL(data.linkedin)}}{${line(data.linkedin)}}`,
    data.github && String.raw`\href{${safeURL(data.github)}}{${line(data.github)}}`,
  ].filter(Boolean).join(String.raw`\\[4pt]`)
  sections.push(String.raw`\noindent\begin{tabular*}{\textwidth}{@{}l@{\extracolsep{\fill}}l@{}}
\begin{tabular}[t]{l}
${leftHeader}
\end{tabular} &
\begin{tabular}[t]{l}
\small
${rightHeader}
\end{tabular}
\end{tabular*}
\vspace{-4pt}\noindent`)
  const addSection = (title: string, content: string[]) => {
    if (!content.length) return
    sections.push(String.raw`\resumeSection{${title}}` + '\n' + content.join('\n'))
  }

  if (data.summary.trim()) addSection('Summary', [String.raw`\begin{itemize}[leftmargin=0.15in, label={}]`, String.raw`\item ${line(data.summary)}`, String.raw`\end{itemize}`])

  const experienceItems = data.experience
    .filter((item) => item.company || item.title || item.dates || item.bullets.some((bullet) => bullet.trim()))
    .flatMap((item) => [
      String.raw`\resumeSubHeadingListStart`,
      ...(item.company || item.stack ? [String.raw`\resumeCompanyHeading{${item.companyURL ? String.raw`\href{${safeURL(item.companyURL)}}{${line(item.company)}}` : line(item.company)}}{${item.stack ? `Stack: ${line(item.stack).replace(/\|/g, String.raw`$\mid$`)}` : ''}}`] : []),
      ...(item.title || item.dates ? [String.raw`\resumeSubheadingTitleDate{${line(item.title)}}{${line(item.dates)}}`] : []),
      String.raw`\resumeItemListStart`,
      ...item.bullets.filter((bullet) => bullet.trim()).map((bullet) => String.raw`\resumeItem{${escapeLatex(bullet.trim())}}`),
      String.raw`\resumeItemListEnd`,
      String.raw`\resumeSubHeadingListEnd`,
    ])
  if (experienceItems.length) addSection('Experience', experienceItems)

  const projectItems = data.projects
    .filter((item) => item.name || item.url || item.description.some((text) => text.trim()))
    .flatMap((item) => {
      const title = [
        item.name && String.raw`\textbf{${line(item.name)}}`,
        item.url && String.raw`{\scriptsize ~\textbar~\textcolor{softblue}{\href{${safeURL(item.url)}}{Source Code}}}`,
        item.liveURL && String.raw`{\scriptsize ~\textbar~\textcolor{softblue}{\href{${safeURL(item.liveURL)}}{Live Link}}}`,
      ].filter(Boolean).join('')
      return [
        String.raw`\resumeSubHeadingListStart`,
        String.raw`\resumeProjectHeading{${title}}{}`,
        String.raw`\resumeItemListStart`,
        ...item.description.filter((description) => description.trim()).map((description) => String.raw`\resumeItem{${escapeLatex(description.trim()).replace(/RubyLLM, OpenAI, and GoodJob/g, String.raw`\textbf{RubyLLM, OpenAI, and GoodJob}`).replace(/Stack: (.*)/, String.raw`Stack: \textit{$1}`)}}`),
        String.raw`\resumeItemListEnd`,
        String.raw`\resumeSubHeadingListEnd`,
      ]
    })
  if (projectItems.length) addSection('Projects', projectItems)

  if (data.skills.trim()) {
    const skills = data.skills.split('\n').map((skillLine) => line(skillLine)).filter(Boolean)
    addSection('Technical Skills', [
      String.raw`\begin{itemize}[leftmargin=0.15in, label={}]`,
      String.raw`\small\item{${skills.map((skill) => skill.replace(/^([^:]+):/, String.raw`\textbf{$1}:`)).join(String.raw`\\`)}}`,
      String.raw`\end{itemize}`,
    ])
  }

  const educationItems = data.education
    .filter((item) => item.school || item.degree || item.dates)
    .flatMap((item) => [
      String.raw`\resumeSubHeadingListStart`,
      String.raw`\resumeSubheading{${line(item.school)}}{${line(item.location)}}{${line(item.degree)}}{${line(item.dates)}}`,
      String.raw`\resumeSubHeadingListEnd`,
    ])
  if (educationItems.length) addSection('Education', educationItems)

  sections.push(String.raw`\end{document}`)
  return sections.join('\n\n')
}

function list(items: string[]): string[] {
  const entries = items.filter((item) => item.trim())
  if (!entries.length) return []
  return [
    String.raw`\begin{itemize}`,
    ...entries.map((entry) => String.raw`\resumeItem{${escapeLatex(entry.trim())}}`),
    String.raw`\end{itemize}`,
  ]
}

function safeURL(value: string): string {
  const url = value.trim()
  if (/^https?:\/\//i.test(url)) return line(url)
  return String.raw`https://${line(url)}`
}

export function blankExperience(): Experience {
  return { company: '', companyURL: '', stack: '', title: '', dates: '', bullets: [''] }
}

export function blankProject(): Project {
  return { name: '', url: '', liveURL: '', description: [''] }
}

export function blankEducation(): Education {
  return { school: '', degree: '', location: '', dates: '' }
}

export function blankResume(): ResumeData {
  return {
    name: '',
    email: '',
    phone: '',
    location: '',
    website: '',
    linkedin: '',
    github: '',
    summary: '',
    experience: [blankExperience()],
    projects: [],
    skills: '',
    education: [blankEducation()],
  }
}
