## 1. Describe a time the requirements were unclear. What did you do?

First, I look at what I already have. I read the source code, check how the current features of the product work, and see if there is a similar feature in other real products. After that, I go back to the BA with my questions. I ask them to make the requirement clear, and I also ask about the priority and the deadline for the task.

## 2. Tell us about a time AI-generated code was wrong or risky. How did you catch it and what did you do?

I've seen AI get things wrong in three places.

- **Business logic:** AI often makes wrong assumptions that don't match what the feature really needs. If I don't catch it, I end up building the feature the wrong way.
- **Code:** It writes more code than I asked for. For example, I ask for `findByID` and it also adds `updateByID`, `deleteByID` and more. Sometimes it also overengineers a simple idea.
- **Database:** It likes to create extra tables that we don't really need, or it picks a design that doesn't fit the existing database of the project. It also adds indexes we don't use.

## 3. What is the fastest you have shipped something real? What did you choose to skip or defer to get there?

Lately, simple UI tasks go very fast. When the source code is already well organized, I can build new features on top of it quickly, and the code AI generates follows the same style as the rest of the project.

- When a feature is needed fast, I skip most of the brainstorming and analysis AI gives me at the start. I don't spend much time on it. I only ask for a short, detailed spec before I start coding.
- I never skip testing. First I use AI to test, then I review the code and check security, and after that I test the new feature again myself.

## 4. How do you keep quality high when AI makes it easy to produce a lot of code quickly?

- I keep learning new technologies.
- I get involved in other work outside coding so I understand the product, the domain and what customers need. Then I use that knowledge when we build the next features.
